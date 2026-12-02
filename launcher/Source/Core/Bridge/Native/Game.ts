import { invoke } from "@tauri-apps/api/core";
import { open } from "@tauri-apps/plugin-dialog";
import { Definitions, ProjectDefinitions } from "./Definitions";
import { ShowSimpleDialog, YesOrNoDialog } from "./Dialogs";
import { IsWindows, Join, Parent } from "./Paths";
import { SaveSettings, Settings } from "./Settings";
import { CheckMacInstall, InstallMacRedirect, IsMacBuildInstalled, LaunchMacGame, MacExecutable, StopMacGame } from "./MacGame";

const Name = ProjectDefinitions.Name;
const Anticheat = ProjectDefinitions.Anticheat;
const PakExtensions = [".pak", ".sig", ".ucas", ".utoc"];
const Executables = {
  Launcher: "FortniteLauncher.exe",
  BE: "FortniteClient-Win64-Shipping_BE.exe",
  EAC: "FortniteClient-Win64-Shipping_EAC.exe",
  Shipping: "FortniteClient-Win64-Shipping.exe",
};
const CloseOnStop = [
  ...Object.values(Executables),
  Anticheat,
  `${Name}_EAC`,
  "FModel",
  "Easy Anti-Cheat Bootstrapper",
  "Easy Anti-Cheat launcher",
  "EpicGamesLauncher",
  "CrashReportClient",
  MacExecutable,
];

const Exists = (Path: string) => invoke<boolean>("path_exists", { path: Path });
const IsDir = (Path: string) => invoke<boolean>("is_dir", { path: Path });
const Remove = (Path: string) => invoke("remove_path", { path: Path });
const ListFiles = (Path: string) => invoke<string[]>("list_files", { path: Path });
const Binaries = (Root: string) => Join(Root, "FortniteGame", "Binaries", "Win64");
const Paks = (Root: string) => Join(Root, "FortniteGame", "Content", "Paks");
const SplashPath = (Root: string) => Join(Root, "FortniteGame", "Content", "Splash", "Splash.bmp");

export function IsGameRunning(): Promise<boolean> {
  return invoke<boolean>("is_game_running", { names: [Executables.Shipping, Executables.EAC, Executables.BE, MacExecutable] });
}

export async function StopGame(): Promise<void> {
  if (!IsWindows()) await StopMacGame().catch(() => {});
  await invoke("kill_processes", { names: CloseOnStop });
}

async function DownloadFile(Url: string, Directory: string, FileName: string): Promise<void> {
  try {
    await invoke("download_file", { url: Url, directory: Directory, fileName: FileName, message: Definitions.DownloadMessage });
  } catch (Error) {
    await ShowSimpleDialog(
      `Error: ${Error}\nPath: ${Directory}\nFile: ${FileName}\nFailed to install required files. Please check your internet connection and try again.`,
      "Error",
    );
  }
}

export async function ApplyGameSettings(Args: Record<string, unknown>): Promise<void> {
  const Options = await Settings();
  if (typeof Args.Path === "string" && Args.Path.trim()) Options.FortnitePath = Args.Path;
  if (typeof Args.BubbleBuilds === "boolean") Options.IsBubbleBuildsEnabled = Args.BubbleBuilds;
  if (typeof Args.Email === "string") Options.Email = Args.Email;
  if (typeof Args.Password === "string") Options.Password = Args.Password;
  await SaveSettings();
}

async function IsPathValid(Path: string): Promise<boolean> {
  return (await IsDir(Path)) && (await IsDir(Join(Path, "Engine"))) && (await IsDir(Join(Path, "FortniteGame")));
}

async function FindValidInstallationPath(Selected: string): Promise<string | null> {
  for (let Current: string | null = Selected; Current; Current = Parent(Current)) {
    if (await IsPathValid(Current)) return Current;
    if (Parent(Current) === Current) break;
  }
  return null;
}

export async function PickFolder(Title: string): Promise<string | null> {
  const Picked = await open({ directory: true, multiple: false, title: Title });
  return typeof Picked === "string" ? Picked : null;
}

export async function PickAndValidateInstallFolder(): Promise<{ Path: string }> {
  const Picked = await PickFolder("Select Folder");
  if (!Picked) throw new Error("No folder was selected. Please select a valid installation folder.");
  if ([".rar", ".zip", ".7z"].some((Extension) => Picked.toLowerCase().endsWith(Extension)))
    throw new Error("The selected file appears to be compressed. Please extract it using a third party extraction tool.");

  const Resolved = await FindValidInstallationPath(Picked);
  if (!Resolved) throw new Error("The specified path must include both the 'FortniteGame' and 'Engine' folders.");

  (await Settings()).FortnitePath = Resolved;
  await SaveSettings();
  return { Path: Resolved };
}

export async function IsBuildInstalled(Path: string): Promise<boolean> {
  if (!IsWindows()) return IsMacBuildInstalled(Path);
  if (!Path.trim()) return false;
  const Executable = Join(Binaries(Path), Executables.Shipping);
  if (!(await Exists(Executable)) || !(await Exists(SplashPath(Path)))) return false;
  return invoke<boolean>("file_contains", { path: Executable, signature: `++Fortnite+Release-${ProjectDefinitions.Build}-CL-` });
}

export async function GetBuildSplash(Path: string) {
  if (!Path.trim()) return null;
  const Data = await invoke<string | null>("read_base64", { path: SplashPath(Path) });
  return Data ? { Data, Mime: "image/bmp" } : null;
}

export async function UninstallGame(Path: string): Promise<boolean> {
  if (!Path.trim() || !(await IsDir(Path))) throw new Error("Could not find the Fortnite Version at the specified location.");
  await Remove(Path);

  const Options = await Settings();
  if (Options.FortnitePath.toLowerCase() === Path.toLowerCase()) {
    Options.FortnitePath = "";
    await SaveSettings();
  }
  return true;
}

export function DownloadBuild(Path: string): Promise<void> {
  return invoke("download_build", {
    destination: Path,
    fileName: `++${Name}+Release-${ProjectDefinitions.Build}-CL-${ProjectDefinitions.ContentLevel}-Windows.zip`,
    pageUrl: Definitions.BuildPageURL,
    pattern: Definitions.BuildArchivePattern,
  });
}

async function RemoveMatching(Directory: string, Fragment: string): Promise<void> {
  for (const File of await ListFiles(Directory)) {
    if (File.toLowerCase().includes(Fragment.toLowerCase())) await Remove(Join(Directory, File));
  }
}

async function DownloadPakChunks(GamePath: string): Promise<void> {
  const PakPath = Paks(GamePath);
  if (!(await IsDir(PakPath))) return ShowSimpleDialog("", "Corrupted Data Detected");

  const CDN = Definitions.CDN_URL;
  await RemoveMatching(PakPath, Name);
  await DownloadFile(`${CDN}/${Name}Mods.ucas`, PakPath, `pakchunk${Name}-WindowsClient_p.ucas`);
  await DownloadFile(`${CDN}/${Name}Mods.utoc`, PakPath, `pakchunk${Name}-WindowsClient_p.utoc`);
  await DownloadFile(`${CDN}/S17_Univeral.pak`, PakPath, `pakchunk${Name}-WindowsClient_p.pak`);
  await DownloadFile(`${CDN}/S17_Univeral.sig`, PakPath, `pakchunk${Name}-WindowsClient_p.sig`);

  await RemoveMatching(PakPath, "LowMesh");
  if (!(await Settings()).IsBubbleBuildsEnabled) return;
  await DownloadFile(`${CDN}/LowMesh.ucas`, PakPath, "pakchunkLowMesh-WindowsClient_p.ucas");
  await DownloadFile(`${CDN}/LowMesh.utoc`, PakPath, "pakchunkLowMesh-WindowsClient_p.utoc");
  await DownloadFile(`${CDN}/S17_Univeral.pak`, PakPath, "pakchunkLowMesh-WindowsClient_p.pak");
  await DownloadFile(`${CDN}/S17_Univeral.sig`, PakPath, "pakchunkLowMesh-WindowsClient_p.sig");
}

async function DownloadAnticheat(GamePath: string): Promise<void> {
  const Options = await Settings();
  if (IsWindows() && !Options.AnticheatProtected) {
    const Accepted = await YesOrNoDialog(
      `We've noticed that ${Anticheat} isn't excluded. This could prevent it from loading in the game. Would you like to add it to the exclusion list?`,
      "Exclusion Warning",
      "error",
    );
    if (Accepted) {
      Options.AnticheatProtected = await invoke<boolean>("add_defender_exclusion", { path: Join(GamePath, `${Anticheat}.exe`) });
      await SaveSettings();
    }
  }

  if (!(await IsDir(GamePath)))
    return ShowSimpleDialog(
      `It appears that your build is corrupted and Fortnite cannot be located. Please re-download Chapter ${ProjectDefinitions.Chapter} Season ${ProjectDefinitions.Season} (${ProjectDefinitions.Build}) to resolve this issue.`,
      "Failed to Download Anticheat",
    );

  await DownloadFile(`${Definitions.AC_CDN_URL}/${Anticheat}.exe`, GamePath, `${Anticheat}.exe`);
}

async function DownloadD3DCompiler(): Promise<void> {
  const System = await invoke<string | null>("system_dir");
  if (!System || (await Exists(Join(System, "D3DCompiler_43.dll")))) return;
  await DownloadFile(`${Definitions.CDN_URL}/D3DCompiler_43.dll`, System, "D3DCompiler_43.dll");
}

export async function DownloadRequiredFiles(Args: Record<string, unknown>): Promise<boolean> {
  await ApplyGameSettings(Args);
  if (!IsWindows()) return InstallMacRedirect();
  const GamePath = (await Settings()).FortnitePath;

  if (Definitions.EnableAnticheat) {
    for (const File of ["EasyAntiCheat", `${Name}_EAC.exe`, `${Anticheat}.exe`]) await Remove(Join(GamePath, File)).catch(() => {});
  }

  await DownloadPakChunks(GamePath);
  if (Definitions.EnableAnticheat) await DownloadAnticheat(GamePath);
  await DownloadD3DCompiler();
  return true;
}

function AllowedContentFiles(BubbleBuilds: boolean): Set<string> {
  const Files = new Set<string>(["global.ucas", "global.utoc"]);
  const Add = (Base: string) => PakExtensions.forEach((Extension) => Files.add(`${Base}${Extension}`.toLowerCase()));
  const AddWithOptional = (Chunk: string) => {
    Add(`pakchunk${Chunk}-WindowsClient`);
    Add(`pakchunk${Chunk}optional-WindowsClient`);
  };

  Add("pakChunkEarly-WindowsClient");
  Add(`pakchunk${Name}-WindowsClient_p`);
  if (BubbleBuilds) Add("pakchunkLowMesh-WindowsClient_p");

  ["0", "2", "5", "7", "8", "9", "10", "11", "11_s1"].forEach(AddWithOptional);
  for (let SubChunk = 1; SubChunk <= 29; SubChunk++) AddWithOptional(`10_s${SubChunk}`);

  const OptionalHigh = new Set(["1002", "1004", "1007", "1009", "1010", "1011", "1012", "1013", "1014"]);
  for (let Chunk = 1000; Chunk <= 1014; Chunk++) {
    const Id = String(Chunk);
    if (OptionalHigh.has(Id)) AddWithOptional(Id);
    else Add(`pakchunk${Id}-WindowsClient`);
  }

  return Files;
}

export async function CheckIntegrity(Args: Record<string, unknown>): Promise<boolean> {
  await ApplyGameSettings(Args);
  if (!IsWindows()) return CheckMacInstall((await Settings()).FortnitePath);
  const Options = await Settings();
  const ContentPath = Paks(Options.FortnitePath);

  try {
    if (!(await IsDir(ContentPath))) {
      await ShowSimpleDialog("", "Corrupted Data Detected");
      return false;
    }

    const Allowed = AllowedContentFiles(Options.IsBubbleBuildsEnabled);
    const Actual = (await ListFiles(ContentPath)).filter((File) => PakExtensions.some((Extension) => File.toLowerCase().endsWith(Extension)));
    const Unexpected = Actual.filter((File) => !Allowed.has(File.toLowerCase()));

    if (Unexpected.length > 0) {
      const ShouldRemove = await YesOrNoDialog(
        `We found some files in your Fortnite installation that shouldn't be there:\n\n${Unexpected.join("\n")}\n\nWould you like us to remove them?`,
        "Unrecognized Files Found",
      );
      if (!ShouldRemove) return false;
      for (const File of Unexpected) await Remove(Join(ContentPath, File));
    }

    const Present = new Set(Actual.map((File) => File.toLowerCase()));
    if ([...Allowed].some((File) => !Present.has(File))) {
      await ShowSimpleDialog("", "Corrupted Data Detected");
      return false;
    }

    return true;
  } catch (Error) {
    await ShowSimpleDialog(String(Error), "CheckForCorruption");
    return false;
  }
}

export async function LaunchGame(Args: Record<string, unknown>): Promise<boolean> {
  await ApplyGameSettings(Args);
  await StopGame();

  const Options = await Settings();
  if (!IsWindows()) {
    await LaunchMacGame(Options.FortnitePath, Options.Email, Options.Password);
    return true;
  }
  const Root = Options.FortnitePath;
  const Directory = Binaries(Root);
  const Shipping = Join(Directory, Executables.Shipping);
  const CommonArgs = Definitions.EnableAnticheat
    ? `-GAME_PATH="${Shipping}"`
    : "-epicapp=Fortnite -epicenv=Prod -epiclocale=en-us -epicportal -nobe -fromfl=eac -skippatchcheck -AUTH_TYPE=epic";

  const Helper = (Executable: string) => ({ file: Join(Directory, Executable), args: "", workingDirectory: Directory, suspend: true, killOnExit: [] });

  try {
    await invoke("launch_game", {
      steps: [
        Helper(Executables.Launcher),
        Helper(Executables.BE),
        Helper(Executables.EAC),
        {
          file: Definitions.EnableAnticheat ? Join(Root, `${Anticheat}.exe`) : Shipping,
          args: `-AUTH_LOGIN=${Options.Email} -AUTH_PASSWORD=${Options.Password} ${CommonArgs}`,
          workingDirectory: Root,
          suspend: false,
          killOnExit: CloseOnStop,
        },
      ],
    });
  } catch (Error) {
    await ShowSimpleDialog(String(Error), "Whoops! Something went wrong.");
  }

  return true;
}
