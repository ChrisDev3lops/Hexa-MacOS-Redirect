import { invoke } from "@tauri-apps/api/core";
import { EvoraApiURL } from "./Definitions";
import { ShowSimpleDialog, YesOrNoDialog } from "./Dialogs";

export const MacExecutable = "FortniteClient-Mac-Shipping";

const HardenedRuntime = "HARDENED_RUNTIME";

interface MacInstall {
  binary: string;
  bundle: string | null;
  hardened: boolean;
}

export function FindMacGame(Root: string): Promise<MacInstall> {
  return invoke<MacInstall>("mac_find_game", { root: Root });
}

export async function IsMacBuildInstalled(Root: string): Promise<boolean> {
  if (!Root.trim()) return false;
  return FindMacGame(Root)
    .then(() => true)
    .catch(() => false);
}

export async function CheckMacInstall(Root: string): Promise<boolean> {
  try {
    await FindMacGame(Root);
    return true;
  } catch (Error) {
    await ShowSimpleDialog(String(Error), "Fortnite Not Found");
    return false;
  }
}

export async function InstallMacRedirect(): Promise<boolean> {
  try {
    await invoke<string>("mac_install_redirect", { backend: EvoraApiURL });
    return true;
  } catch (Error) {
    await ShowSimpleDialog(`${Error}\n\nMake sure the Evora backend is running at ${EvoraApiURL}.`, "Failed to Download Redirect");
    return false;
  }
}

async function PrepareMacGame(Root: string): Promise<boolean> {
  const Accepted = await YesOrNoDialog(
    "This Fortnite build blocks the Evora redirect. The launcher can re-sign your copy of the game so it loads. Only do this on a copy you own. Continue?",
    "Re-sign Fortnite",
  );
  if (!Accepted) return false;
  try {
    await invoke("mac_prepare_game", { root: Root });
    return true;
  } catch (Error) {
    await ShowSimpleDialog(String(Error), "Failed to Re-sign Fortnite");
    return false;
  }
}

export async function LaunchMacGame(Root: string, Email: string, Password: string): Promise<void> {
  const Launch = () => invoke("mac_launch_game", { root: Root, backend: EvoraApiURL, email: Email, password: Password });

  try {
    await Launch();
  } catch (Error) {
    if (String(Error) !== HardenedRuntime) {
      await ShowSimpleDialog(String(Error), "Whoops! Something went wrong.");
      return;
    }
    if (!(await PrepareMacGame(Root))) return;
    await Launch().catch((Retry) => ShowSimpleDialog(String(Retry), "Whoops! Something went wrong."));
  }
}

export function StopMacGame(): Promise<void> {
  return invoke("mac_stop_game");
}
