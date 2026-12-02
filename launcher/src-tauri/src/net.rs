use std::collections::HashMap;
use std::sync::LazyLock;

use base64::Engine;
use serde::Serialize;

pub static CLIENT: LazyLock<reqwest::Client> = LazyLock::new(|| {
    reqwest::Client::builder()
        .user_agent(concat!("Evora Launcher/", env!("CARGO_PKG_VERSION")))
        .build()
        .expect("http client")
});

pub fn error(error: impl std::fmt::Display) -> String {
    error.to_string()
}

fn is_web_url(url: &str) -> bool {
    url.starts_with("https://") || url.starts_with("http://")
}

#[derive(Serialize)]
#[serde(rename_all = "PascalCase")]
pub struct ImagePayload {
    data: String,
    mime: String,
}

#[tauri::command]
pub async fn fetch_text(url: String) -> Result<String, String> {
    let response = CLIENT.get(&url).send().await.map_err(error)?.error_for_status().map_err(error)?;
    response.text().await.map_err(error)
}

#[tauri::command]
pub async fn fetch_image(url: String) -> Result<Option<ImagePayload>, String> {
    if !is_web_url(&url) {
        return Ok(None);
    }

    let response = CLIENT.get(&url).send().await.map_err(error)?;
    if !response.status().is_success() {
        return Ok(None);
    }

    let mime = response
        .headers()
        .get(reqwest::header::CONTENT_TYPE)
        .and_then(|value| value.to_str().ok())
        .map(|value| value.split(';').next().unwrap_or(value).trim().to_string())
        .unwrap_or_else(|| "image/png".into());
    let bytes = response.bytes().await.map_err(error)?;

    Ok(Some(ImagePayload { data: base64::engine::general_purpose::STANDARD.encode(bytes), mime: mime }))
}

#[tauri::command]
pub async fn post_form(url: String, form: HashMap<String, String>, headers: HashMap<String, String>) -> Result<String, String> {
    let mut request = CLIENT.post(&url).form(&form);
    for (name, value) in headers {
        request = request.header(name, value);
    }

    let response = request.send().await.map_err(error)?;
    response.text().await.map_err(error)
}
