use std::fs;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicBool, Ordering};
use std::time::{Duration, Instant};

use futures_util::StreamExt;
use serde_json::json;
use tauri::{AppHandle, Emitter, State};
use tokio::io::AsyncWriteExt;

use crate::net::{error, CLIENT};

const REPORT_INTERVAL: Duration = Duration::from_millis(100);
const PAUSE_POLL: Duration = Duration::from_millis(250);
const AUXILIARY_EVENT: &str = "auxiliary-download-progress";
const BUILD_EVENT: &str = "build-download-progress";
const CANCELLED: &str = "The build download was cancelled.";

#[derive(Default)]
pub struct BuildState {
    running: AtomicBool,
    paused: AtomicBool,
    cancelled: AtomicBool,
}

fn report(app: &AppHandle, downloaded: u64, total: u64, extracted: usize, files: usize, status: &str, file_name: &str) {
    let _ = app.emit(
        BUILD_EVENT,
        json!({ "downloaded": downloaded, "total": total, "ExtractedFiles": extracted, "TotalFiles": files, "status": status, "file_name": file_name }),
    );
}

#[tauri::command]
pub async fn download_file(app: AppHandle, url: String, directory: String, file_name: String, message: String) -> Result<(), String> {
    let response = CLIENT.get(&url).send().await.map_err(error)?.error_for_status().map_err(error)?;
    let total = response.content_length().unwrap_or(0);
    let mut output = tokio::fs::File::create(Path::new(&directory).join(&file_name)).await.map_err(error)?;
    let mut stream = response.bytes_stream();
    let mut downloaded = 0u64;
    let mut reported = Instant::now();

    let emit = |downloaded: u64| {
        let _ = app.emit(
            AUXILIARY_EVENT,
            json!({ "downloaded": downloaded, "total": total, "ExtractedFiles": 0, "TotalFiles": 0, "status": "downloading", "file_name": file_name, "Message": message }),
        );
    };

    while let Some(chunk) = stream.next().await {
        let chunk = chunk.map_err(error)?;
        output.write_all(&chunk).await.map_err(error)?;
        downloaded += chunk.len() as u64;

        if reported.elapsed() >= REPORT_INTERVAL {
            reported = Instant::now();
            emit(downloaded);
        }
    }

    output.flush().await.map_err(error)?;
    emit(downloaded);
    Ok(())
}

async fn resolve_url(page_url: &str, pattern: &str) -> Result<String, String> {
    let page = CLIENT.get(page_url).send().await.map_err(error)?.error_for_status().map_err(error)?.text().await.map_err(error)?;
    let expression = regex::Regex::new(pattern).map_err(error)?;
    expression
        .find(&page)
        .map(|found| found.as_str().replace("&amp;", "&"))
        .ok_or_else(|| "The build download page did not provide a valid ZIP URL.".into())
}

async fn download_archive(app: &AppHandle, state: &BuildState, url: &str, partial: &Path, file_name: &str) -> Result<(), String> {
    let existing = fs::metadata(partial).map(|meta| meta.len()).unwrap_or(0);
    let mut request = CLIENT.get(url);
    if existing > 0 {
        request = request.header(reqwest::header::RANGE, format!("bytes={existing}-"));
    }

    let response = request.send().await.map_err(error)?.error_for_status().map_err(error)?;
    let resumed = existing > 0 && response.status() == reqwest::StatusCode::PARTIAL_CONTENT;
    let mut downloaded = if resumed { existing } else { 0 };
    let total = response.content_length().unwrap_or(0) + downloaded;

    let mut output = tokio::fs::OpenOptions::new()
        .create(true)
        .write(true)
        .append(resumed)
        .truncate(!resumed)
        .open(partial)
        .await
        .map_err(error)?;
    let mut stream = response.bytes_stream();
    let mut reported = Instant::now();

    loop {
        while state.paused.load(Ordering::SeqCst) {
            if state.cancelled.load(Ordering::SeqCst) {
                return Err(CANCELLED.into());
            }
            report(app, downloaded, total, 0, 0, "paused", file_name);
            tokio::time::sleep(PAUSE_POLL).await;
        }

        if state.cancelled.load(Ordering::SeqCst) {
            return Err(CANCELLED.into());
        }

        let Some(chunk) = stream.next().await else { break };
        let chunk = chunk.map_err(error)?;
        output.write_all(&chunk).await.map_err(error)?;
        downloaded += chunk.len() as u64;

        if reported.elapsed() >= REPORT_INTERVAL {
            reported = Instant::now();
            report(app, downloaded, total, 0, 0, "downloading", file_name);
        }
    }

    output.flush().await.map_err(error)?;
    report(app, downloaded, total, 0, 0, "downloading", file_name);
    Ok(())
}

fn extract(app: &AppHandle, state: &BuildState, destination: &Path, archive: &Path, file_name: &str) -> Result<(), String> {
    let mut package = zip::ZipArchive::new(fs::File::open(archive).map_err(error)?).map_err(error)?;
    let total = package.len();
    let mut reported = Instant::now();

    report(app, 0, 0, 0, total, "extracting", file_name);

    for index in 0..total {
        if state.cancelled.load(Ordering::SeqCst) {
            return Err(CANCELLED.into());
        }

        let mut entry = package.by_index(index).map_err(error)?;
        let relative = entry
            .enclosed_name()
            .ok_or_else(|| format!("The build archive contains an unsafe entry: {}", entry.name()))?;
        let target: PathBuf = destination.join(relative);

        if entry.is_dir() {
            fs::create_dir_all(&target).map_err(error)?;
        } else {
            if let Some(parent) = target.parent() {
                fs::create_dir_all(parent).map_err(error)?;
            }
            let mut output = fs::File::create(&target).map_err(error)?;
            std::io::copy(&mut entry, &mut output).map_err(error)?;
        }

        if reported.elapsed() >= REPORT_INTERVAL {
            reported = Instant::now();
            report(app, 0, 0, index + 1, total, "extracting", file_name);
        }
    }

    report(app, 0, 0, total, total, "complete", file_name);
    Ok(())
}

#[tauri::command]
pub async fn download_build(
    app: AppHandle,
    state: State<'_, BuildState>,
    destination: String,
    file_name: String,
    page_url: String,
    pattern: String,
) -> Result<(), String> {
    if state.running.swap(true, Ordering::SeqCst) {
        return Err("A build download is already running.".into());
    }
    state.paused.store(false, Ordering::SeqCst);
    state.cancelled.store(false, Ordering::SeqCst);

    let result = async {
        let destination = PathBuf::from(&destination);
        fs::create_dir_all(&destination).map_err(error)?;

        let archive = destination.join(&file_name);
        let partial = destination.join(format!("{file_name}.part"));
        let url = resolve_url(&page_url, &pattern).await?;

        download_archive(&app, &state, &url, &partial, &file_name).await?;
        fs::rename(&partial, &archive).map_err(error)?;

        let extractor = app.clone();
        let name = file_name.clone();
        let archive_path = archive.clone();
        let handle = extractor.clone();
        tauri::async_runtime::spawn_blocking(move || {
            let state = tauri::Manager::state::<BuildState>(&handle);
            extract(&extractor, &state, &destination, &archive_path, &name)
        })
        .await
        .map_err(error)??;

        fs::remove_file(&archive).map_err(error)
    }
    .await;

    state.running.store(false, Ordering::SeqCst);
    state.paused.store(false, Ordering::SeqCst);
    result
}

#[tauri::command]
pub fn pause_build(state: State<'_, BuildState>) {
    state.paused.store(true, Ordering::SeqCst);
}

#[tauri::command]
pub fn resume_build(state: State<'_, BuildState>) {
    state.paused.store(false, Ordering::SeqCst);
}

#[tauri::command]
pub fn cancel_build(state: State<'_, BuildState>) {
    state.paused.store(false, Ordering::SeqCst);
    state.cancelled.store(true, Ordering::SeqCst);
}
