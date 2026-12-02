use std::fs;
use std::io::Read;
use std::path::{Path, PathBuf};

use base64::Engine;
use tauri::{AppHandle, Manager};

use crate::net::error;

const CHUNK_SIZE: usize = 1024 * 1024;

#[tauri::command]
pub fn path_exists(path: String) -> bool {
    Path::new(&path).exists()
}

#[tauri::command]
pub fn is_dir(path: String) -> bool {
    Path::new(&path).is_dir()
}

#[tauri::command]
pub fn list_files(path: String) -> Result<Vec<String>, String> {
    let mut names = Vec::new();
    for entry in fs::read_dir(&path).map_err(error)? {
        let entry = entry.map_err(error)?;
        if entry.file_type().map_err(error)?.is_file() {
            names.push(entry.file_name().to_string_lossy().into_owned());
        }
    }
    Ok(names)
}

#[tauri::command]
pub fn remove_path(path: String) -> Result<(), String> {
    let target = Path::new(&path);
    if target.is_dir() {
        fs::remove_dir_all(target).map_err(error)
    } else if target.exists() {
        fs::remove_file(target).map_err(error)
    } else {
        Ok(())
    }
}

#[tauri::command]
pub fn read_base64(path: String) -> Option<String> {
    fs::read(&path).ok().map(|bytes| base64::engine::general_purpose::STANDARD.encode(bytes))
}

fn contains(haystack: &[u8], needle: &[u8]) -> bool {
    haystack.windows(needle.len()).any(|window| window == needle)
}

/// Scans a (potentially very large) file for an ASCII or UTF-16LE signature.
#[tauri::command]
pub async fn file_contains(path: String, signature: String) -> Result<bool, String> {
    tauri::async_runtime::spawn_blocking(move || {
        let ascii = signature.as_bytes().to_vec();
        let unicode: Vec<u8> = signature.encode_utf16().flat_map(|unit| unit.to_le_bytes()).collect();
        let overlap = ascii.len().max(unicode.len()) - 1;

        let mut file = fs::File::open(&path).map_err(error)?;
        let mut window = vec![0u8; overlap + CHUNK_SIZE];
        let mut carried = 0;

        loop {
            let read = file.read(&mut window[carried..]).map_err(error)?;
            if read == 0 {
                return Ok(false);
            }

            let filled = carried + read;
            if contains(&window[..filled], &ascii) || contains(&window[..filled], &unicode) {
                return Ok(true);
            }

            carried = overlap.min(filled);
            window.copy_within(filled - carried..filled, 0);
        }
    })
    .await
    .map_err(error)?
}

fn config_path(app: &AppHandle) -> Result<PathBuf, String> {
    Ok(app.path().app_data_dir().map_err(error)?.join("Config.json"))
}

#[tauri::command]
pub fn read_config(app: AppHandle) -> Result<Option<String>, String> {
    Ok(fs::read_to_string(config_path(&app)?).ok())
}

#[tauri::command]
pub fn write_config(app: AppHandle, json: String) -> Result<(), String> {
    let target = config_path(&app)?;
    if let Some(parent) = target.parent() {
        fs::create_dir_all(parent).map_err(error)?;
    }
    fs::write(target, json).map_err(error)
}

#[tauri::command]
pub fn system_dir() -> Option<String> {
    std::env::var("SystemRoot").ok().map(|root| format!("{root}\\System32"))
}
