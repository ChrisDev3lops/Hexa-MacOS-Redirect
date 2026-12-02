mod download;
mod files;
mod game;
mod mac;
mod net;

pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_opener::init())
        .plugin(tauri_plugin_dialog::init())
        .manage(download::BuildState::default())
        .manage(mac::MacGame::default())
        .invoke_handler(tauri::generate_handler![
            net::fetch_text,
            net::fetch_image,
            net::post_form,
            files::path_exists,
            files::is_dir,
            files::list_files,
            files::remove_path,
            files::read_base64,
            files::file_contains,
            files::read_config,
            files::write_config,
            files::system_dir,
            download::download_file,
            download::download_build,
            download::pause_build,
            download::resume_build,
            download::cancel_build,
            game::launch_game,
            game::is_game_running,
            game::kill_processes,
            game::add_defender_exclusion,
            mac::mac_find_game,
            mac::mac_install_redirect,
            mac::mac_prepare_game,
            mac::mac_launch_game,
            mac::mac_stop_game,
        ])
        .run(tauri::generate_context!())
        .expect("error while running Evora launcher");
}
