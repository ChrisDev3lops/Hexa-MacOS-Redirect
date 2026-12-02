use serde::Deserialize;
use sysinfo::{ProcessesToUpdate, System};

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
#[cfg_attr(not(windows), allow(dead_code))]
pub struct LaunchStep {
    pub file: String,
    pub args: String,
    pub working_directory: String,
    pub suspend: bool,
    pub kill_on_exit: Vec<String>,
}

fn normalize(name: &str) -> String {
    let lower = name.to_ascii_lowercase();
    lower.strip_suffix(".exe").map(str::to_string).unwrap_or(lower)
}

fn processes() -> System {
    let mut snapshot = System::new();
    snapshot.refresh_processes(ProcessesToUpdate::All, true);
    snapshot
}

fn kill(names: &[String]) {
    let wanted: Vec<String> = names.iter().map(|name| normalize(name)).collect();
    for process in processes().processes().values() {
        if wanted.contains(&normalize(&process.name().to_string_lossy())) {
            process.kill();
        }
    }
}

#[tauri::command]
pub fn is_game_running(names: Vec<String>) -> bool {
    let wanted: Vec<String> = names.iter().map(|name| normalize(name)).collect();
    processes().processes().values().any(|process| wanted.contains(&normalize(&process.name().to_string_lossy())))
}

#[tauri::command]
pub fn kill_processes(names: Vec<String>) {
    kill(&names);
}

#[cfg(windows)]
fn suspend_threads(process_id: u32) {
    use windows_sys::Win32::Foundation::{CloseHandle, INVALID_HANDLE_VALUE};
    use windows_sys::Win32::System::Diagnostics::ToolHelp::{CreateToolhelp32Snapshot, Thread32First, Thread32Next, TH32CS_SNAPTHREAD, THREADENTRY32};
    use windows_sys::Win32::System::Threading::{OpenThread, SuspendThread, THREAD_SUSPEND_RESUME};

    unsafe {
        let snapshot = CreateToolhelp32Snapshot(TH32CS_SNAPTHREAD, 0);
        if snapshot == INVALID_HANDLE_VALUE {
            return;
        }

        let mut entry: THREADENTRY32 = std::mem::zeroed();
        entry.dwSize = std::mem::size_of::<THREADENTRY32>() as u32;

        if Thread32First(snapshot, &mut entry) != 0 {
            loop {
                if entry.th32OwnerProcessID == process_id {
                    let thread = OpenThread(THREAD_SUSPEND_RESUME, 0, entry.th32ThreadID);
                    if !thread.is_null() {
                        SuspendThread(thread);
                        CloseHandle(thread);
                    }
                }
                if Thread32Next(snapshot, &mut entry) == 0 {
                    break;
                }
            }
        }

        CloseHandle(snapshot);
    }
}

#[cfg(windows)]
#[tauri::command]
pub fn launch_game(steps: Vec<LaunchStep>) -> Result<(), String> {
    use std::os::windows::process::CommandExt;

    for step in steps {
        let mut child = std::process::Command::new(&step.file)
            .raw_arg(&step.args)
            .current_dir(&step.working_directory)
            .spawn()
            .map_err(|error| format!("{}: {error}", step.file))?;

        if step.suspend {
            suspend_threads(child.id());
        }

        if !step.kill_on_exit.is_empty() {
            std::thread::spawn(move || {
                let _ = child.wait();
                kill(&step.kill_on_exit);
            });
        }
    }

    Ok(())
}

#[cfg(not(windows))]
#[tauri::command]
pub fn launch_game(steps: Vec<LaunchStep>) -> Result<(), String> {
    let _ = steps;
    Err("Fortnite builds can only be launched on Windows.".into())
}

#[tauri::command]
pub fn add_defender_exclusion(path: String) -> bool {
    if !cfg!(windows) {
        return false;
    }

    let inner = format!("Add-MpPreference -ExclusionPath '{}'", path.replace('\'', "''"));
    let outer = format!(
        "Start-process powershell -Verb RunAs -WindowStyle Hidden -Wait -ArgumentList '-NoProfile','-Command',\"{}\"",
        inner.replace('"', "`\"")
    );

    std::process::Command::new("powershell")
        .args(["-NoProfile", "-WindowStyle", "Hidden", "-Command", &outer])
        .status()
        .map(|status| status.success())
        .unwrap_or(false)
}
