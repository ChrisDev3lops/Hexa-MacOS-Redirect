import { EmitLocal } from "./Events";
import { ProjectDefinitions } from "./Definitions";
import { Settings } from "./Settings";
import { StopGame } from "./Game";

const Pending = new Map<number, (Confirmed: boolean) => void>();
let NextId = 0;
let Queue: Promise<unknown> = Promise.resolve();

function Show(Title: string, Content: string, IsYesNo: boolean, Kind: string): Promise<boolean> {
  const Next = Queue.then(
    () =>
      new Promise<boolean>((Resolve) => {
        NextId += 1;
        Pending.set(NextId, Resolve);
        EmitLocal("dialog-request", { Id: NextId, Title, Content, IsYesNo, Kind });
      }),
  );
  Queue = Next.catch(() => {});
  return Next;
}

export function ResolveDialog(Id: number, Confirmed: boolean): void {
  Pending.get(Id)?.(Confirmed);
  Pending.delete(Id);
}

async function ProcessCustomErrors(Content: string, Title: string): Promise<string> {
  if (Content.includes("EasyAntiCheat"))
    return `Easy Anti-Cheat needs to be reinstalled. Go to ${(await Settings()).FortnitePath} and delete the EasyAntiCheat folder and ${ProjectDefinitions.Name}_EAC.exe file, then restart the launcher.`;
  if (Content.includes("being used by another process"))
    return "Fortnite is already running. Close it and try again. If the issue persists, restart your computer.";
  if (Title.includes("Corrupted Data Detected"))
    return `Your game files are corrupted. Download [Fortnite ${ProjectDefinitions.Build}](${ProjectDefinitions.DownloadBuildURL}), extract it, and set the path in the launcher.`;
  if (Content.includes("SSL")) return "Connection issue detected. Download and enable CloudFlare WARP from https://one.one.one.one/ to continue.";
  return Content;
}

export async function ShowSimpleDialog(Content: string, Title: string, Kind = "error"): Promise<void> {
  await StopGame().catch(() => {});
  await Show(Title, await ProcessCustomErrors(Content, Title), false, Kind);
}

export async function YesOrNoDialog(Content: string, Title: string, Kind = "confirm"): Promise<boolean> {
  await StopGame().catch(() => {});
  return Show(Title, Content, true, Kind);
}
