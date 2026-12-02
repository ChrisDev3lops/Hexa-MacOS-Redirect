import { invoke } from "@tauri-apps/api/core";

export interface AppConfig {
  Username: string;
  Email: string;
  Password: string;
  FortnitePath: string;
  SkinUrl: string;
  Theme: string;
  IsSoundEnabled: boolean;
  IsBubbleBuildsEnabled: boolean;
  IsLiquidGlassEnabled: boolean;
  MinimizeOnLaunch: boolean;
  KeepOnTopOnLaunch: boolean;
  RedirectProtected: boolean;
  AnticheatProtected: boolean;
  RememberMe: boolean;
}

const DefaultConfig: AppConfig = {
  Username: "",
  Email: "",
  Password: "",
  FortnitePath: "",
  SkinUrl: "",
  Theme: "",
  IsSoundEnabled: false,
  IsBubbleBuildsEnabled: false,
  IsLiquidGlassEnabled: true,
  MinimizeOnLaunch: false,
  KeepOnTopOnLaunch: false,
  RedirectProtected: false,
  AnticheatProtected: false,
  RememberMe: true,
};

let Options: AppConfig | null = null;

function Parse(Json: string | null): AppConfig | null {
  if (!Json?.trim()) return null;
  try {
    return { ...DefaultConfig, ...JSON.parse(Json) };
  } catch {
    return null;
  }
}

export async function LoadSettings(): Promise<AppConfig> {
  const Stored = Parse(await invoke<string | null>("read_config"));
  Options = Stored ?? { ...DefaultConfig };
  if (!Stored) await SaveSettings();
  return Options;
}

export async function Settings(): Promise<AppConfig> {
  return Options ?? LoadSettings();
}

export async function SaveSettings(): Promise<void> {
  const Current = await Settings();
  const Saved = Current.RememberMe ? Current : { ...Current, Password: "" };
  await invoke("write_config", { json: JSON.stringify(Saved, null, 2) });
}

export async function ApplySettings(Config: Partial<AppConfig>): Promise<void> {
  Object.assign(await Settings(), Config);
  await SaveSettings();
}

export async function SignOut(): Promise<void> {
  (await Settings()).Password = "";
  await SaveSettings();
}
