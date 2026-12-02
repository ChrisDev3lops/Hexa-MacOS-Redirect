use std::fs;
use std::path::{Path, PathBuf};
use std::process::{Child, Command, Stdio};
use std::sync::Mutex;

use serde::Serialize;
use serde_json::json;
use sha2::{Digest, Sha256};
use tauri::{AppHandle, Emitter, Manager, State};

use crate::net::{error, CLIENT};

const REDIRECT_ROUTE: &str = "/evora/redirect/macos";
const REDIRECT_FILE: &str = "libEvoraRedirect.dylib";
const HASH_HEADER: &str = "x-evora-sha256";
const SHIPPING_NAME: &str = "FortniteClient-Mac-Shipping";
const HARDENED_RUNTIME: &str = "HARDENED_RUNTIME";
const EXITED_EVENT: &str = "game-exited";
const AUXILIARY_EVENT: &str = "auxiliary-download-progress";

const ENTITLEMENTS: &str = r#"<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>com.apple.security.cs.allow-dyld-environment-variables</key>
    <true/>
    <key>com.apple.security.cs.disable-library-validation</key>
    <true/>
</dict>
</plist>
"#;

#[derive(Default)]
pub struct MacGame {
    child: Mutex<Option<Child>>,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
pub struct MacInstall {
    binary: String,
    bundle: Option<String>,
    hardened: bool,
}

fn unsupported() -> String {
    "Mac launching is only available on macOS.".into()
}

fn is_executable(path: &Path) -> bool {
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        path.is_file() && fs::metadata(path).map(|meta| meta.permissions().mode() & 0o111 != 0).unwrap_or(false)
    }
    #[cfg(not(unix))]
    {
        path.is_file()
    }
}

fn bundle_binary(bundle: &Path) -> Option<PathBuf> {
    let macos = bundle.join("Contents").join("MacOS");
    let preferred = macos.join(SHIPPING_NAME);
    if is_executable(&preferred) {
        return Some(preferred);
    }
    fs::read_dir(&macos).ok()?.flatten().map(|entry| entry.path()).find(|path| is_executable(path))
}

fn bundles_in(directory: &Path) -> Vec<PathBuf> {
    let Ok(entries) = fs::read_dir(directory) else { return Vec::new() };
    let mut bundles: Vec<PathBuf> = entries
        .flatten()
        .map(|entry| entry.path())
        .filter(|path| path.extension().is_some_and(|extension| extension == "app"))
        .collect();
    bundles.sort_by_key(|path| !path.to_string_lossy().contains(SHIPPING_NAME));
    bundles
}

fn locate(root: &Path) -> Option<(PathBuf, Option<PathBuf>)> {
    if root.extension().is_some_and(|extension| extension == "app") {
        return bundle_binary(root).map(|binary| (binary, Some(root.to_path_buf())));
    }

    let binaries = root.join("FortniteGame").join("Binaries").join("Mac");
    for directory in [binaries.as_path(), root] {
        for bundle in bundles_in(directory) {
            if let Some(binary) = bundle_binary(&bundle) {
                return Some((binary, Some(bundle)));
            }
        }
        let loose = directory.join(SHIPPING_NAME);
        if is_executable(&loose) {
            return Some((loose, None));
        }
    }
    None
}

fn not_found(root: &str) -> String {
    format!("Could not find {SHIPPING_NAME} in {root}. Select the folder that contains FortniteGame and Engine, or the game's .app.")
}

fn uses_hardened_runtime(binary: &Path) -> bool {
    Command::new("codesign")
        .args(["-dv", "--verbose=2"])
        .arg(binary)
        .output()
        .map(|output| {
            let details = String::from_utf8_lossy(&output.stderr);
            details.lines().any(|line| line.contains("flags=") && line.contains("runtime"))
        })
        .unwrap_or(false)
}

fn run(program: &str, args: &[&str], target: &Path) -> Result<(), String> {
    let output = Command::new(program).args(args).arg(target).output().map_err(error)?;
    if output.status.success() {
        Ok(())
    } else {
        Err(format!("{program} failed: {}", String::from_utf8_lossy(&output.stderr).trim()))
    }
}

fn redirect_path(app: &AppHandle) -> Result<PathBuf, String> {
    Ok(app.path().app_data_dir().map_err(error)?.join("Redirect").join(REDIRECT_FILE))
}

fn sha256_hex(bytes: &[u8]) -> String {
    Sha256::digest(bytes).iter().map(|byte| format!("{byte:02x}")).collect()
}

#[tauri::command]
pub fn mac_find_game(root: String) -> Result<MacInstall, String> {
    if !cfg!(target_os = "macos") {
        return Err(unsupported());
    }
    let (binary, bundle) = locate(Path::new(&root)).ok_or_else(|| not_found(&root))?;
    Ok(MacInstall {
        hardened: uses_hardened_runtime(&binary),
        binary: binary.to_string_lossy().into_owned(),
        bundle: bundle.map(|path| path.to_string_lossy().into_owned()),
    })
}

#[tauri::command]
pub async fn mac_install_redirect(app: AppHandle, backend: String) -> Result<String, String> {
    if !cfg!(target_os = "macos") {
        return Err(unsupported());
    }
    let url = format!("{}{REDIRECT_ROUTE}", backend.trim_end_matches('/'));
    let _ = app.emit(AUXILIARY_EVENT, json!({ "downloaded": 0, "total": 0, "status": "downloading", "file_name": REDIRECT_FILE }));

    let response = CLIENT.get(&url).send().await.map_err(error)?.error_for_status().map_err(error)?;
    let expected = response
        .headers()
        .get(HASH_HEADER)
        .and_then(|value| value.to_str().ok())
        .map(str::to_ascii_lowercase);
    let bytes = response.bytes().await.map_err(error)?;

    let actual = sha256_hex(&bytes);
    if let Some(expected) = expected {
        if expected != actual {
            return Err(format!("The redirect from {url} failed verification (expected {expected}, got {actual})."));
        }
    }

    let target = redirect_path(&app)?;
    if let Some(parent) = target.parent() {
        fs::create_dir_all(parent).map_err(error)?;
    }
    let staging = target.with_extension("download");
    fs::write(&staging, &bytes).map_err(error)?;
    fs::rename(&staging, &target).map_err(error)?;

    let _ = Command::new("xattr").args(["-d", "com.apple.quarantine"]).arg(&target).output();
    run("codesign", &["--force", "--sign", "-"], &target)?;

    let total = bytes.len();
    let _ = app.emit(AUXILIARY_EVENT, json!({ "downloaded": total, "total": total, "status": "complete", "file_name": REDIRECT_FILE }));
    Ok(target.to_string_lossy().into_owned())
}

fn clear_quarantine(path: &Path) {
    let _ = Command::new("xattr").args(["-dr", "com.apple.quarantine"]).arg(path).output();
}

fn sign_libraries(directory: &Path) {
    let mut stack = vec![directory.to_path_buf()];
    while let Some(current) = stack.pop() {
        let Ok(entries) = fs::read_dir(&current) else { continue };
        for entry in entries.flatten() {
            let path = entry.path();
            if path.is_dir() {
                stack.push(path);
            } else if path.extension().is_some_and(|extension| extension == "dylib" || extension == "so") {
                let _ = Command::new("codesign").args(["--force", "--sign", "-"]).arg(&path).output();
            }
        }
    }
}

#[tauri::command]
pub fn mac_prepare_game(app: AppHandle, root: String) -> Result<(), String> {
    if !cfg!(target_os = "macos") {
        return Err(unsupported());
    }
    let (binary, bundle) = locate(Path::new(&root)).ok_or_else(|| not_found(&root))?;

    let build_root = Path::new(&root);
    clear_quarantine(build_root);
    sign_libraries(build_root);

    let entitlements = app.path().app_data_dir().map_err(error)?.join("Redirect").join("entitlements.plist");
    if let Some(parent) = entitlements.parent() {
        fs::create_dir_all(parent).map_err(error)?;
    }
    fs::write(&entitlements, ENTITLEMENTS).map_err(error)?;

    let target = bundle.unwrap_or(binary);
    let entitlements_arg = entitlements.to_string_lossy().into_owned();
    run("codesign", &["--force", "--deep", "--sign", "-", "--entitlements", &entitlements_arg], &target)
}

#[tauri::command]
pub async fn mac_launch_game(
    app: AppHandle,
    state: State<'_, MacGame>,
    root: String,
    backend: String,
    email: String,
    password: String,
    extra_args: Option<Vec<String>>,
) -> Result<(), String> {
    if !cfg!(target_os = "macos") {
        return Err(unsupported());
    }
    if state.child.lock().map_err(error)?.as_mut().is_some_and(|child| matches!(child.try_wait(), Ok(None))) {
        return Err("Fortnite is already running.".into());
    }

    let (binary, _) = locate(Path::new(&root)).ok_or_else(|| not_found(&root))?;
    if uses_hardened_runtime(&binary) {
        return Err(HARDENED_RUNTIME.into());
    }

    clear_quarantine(Path::new(&root));
    sign_libraries(Path::new(&root));

    let redirect = redirect_path(&app)?;
    if !redirect.is_file() {
        mac_install_redirect(app.clone(), backend.clone()).await?;
    }

    let backend = backend.trim_end_matches('/').to_string();
    let mut arguments = vec![
        "-epicapp=Fortnite".to_string(),
        "-epicenv=Prod".to_string(),
        "-epiclocale=en-us".to_string(),
        "-epicportal".to_string(),
        "-skippatchcheck".to_string(),
        "-AUTH_TYPE=epic".to_string(),
        format!("-AUTH_LOGIN={email}"),
        format!("-AUTH_PASSWORD={password}"),
        format!("-backend={backend}"),
    ];
    arguments.extend(extra_args.unwrap_or_default());

    let working_directory = binary.parent().map(Path::to_path_buf).unwrap_or_else(|| PathBuf::from(&root));
    let child = Command::new(&binary)
        .args(&arguments)
        .current_dir(working_directory)
        .env("DYLD_INSERT_LIBRARIES", &redirect)
        .env("EVORA_BACKEND", &backend)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .map_err(|failure| format!("{}: {failure}", binary.display()))?;

    let process_id = child.id();
    *state.child.lock().map_err(error)? = Some(child);

    let watcher = app.clone();
    std::thread::spawn(move || {
        let game = watcher.state::<MacGame>();
        let code = loop {
            std::thread::sleep(std::time::Duration::from_millis(500));
            let Ok(mut slot) = game.child.lock() else { break None };
            match slot.as_mut().map(Child::try_wait) {
                Some(Ok(Some(status))) => {
                    *slot = None;
                    break status.code();
                }
                Some(Ok(None)) => continue,
                _ => break None,
            }
        };
        let _ = watcher.emit(EXITED_EVENT, json!({ "pid": process_id, "code": code }));
    });

    Ok(())
}

#[tauri::command]
pub fn mac_stop_game(state: State<'_, MacGame>) -> Result<(), String> {
    if let Some(child) = state.child.lock().map_err(error)?.as_mut() {
        let _ = child.kill();
    }
    Ok(())
}
