import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";
import { getCurrentWindow } from "@tauri-apps/api/window";
import { openUrl } from "@tauri-apps/plugin-opener";
import { GetProjectInfo } from "./Definitions";
import { ResolveDialog } from "./Dialogs";
import { ListenLocal } from "./Events";
import * as Game from "./Game";
import { CheckLogin, FetchImage, FetchPlayerCount, FetchRemotePage } from "./Network";
import { ApplySettings, LoadSettings, SignOut } from "./Settings";

type Args = Record<string, unknown>;

const Text = (Value: unknown) => (typeof Value === "string" ? Value : "");

function OpenExternal(Url: string): Promise<void> {
  return /^https?:\/\//i.test(Url) ? openUrl(Url) : Promise.resolve();
}

const Methods: Record<string, (Args: Args) => unknown> = {
  GetProjectInfo: () => GetProjectInfo(),
  LoadSettings: () => LoadSettings(),
  SaveSettings: (A) => ApplySettings((A.Config as object) ?? {}).then(() => true),
  SignOut: () => SignOut().then(() => true),
  CheckLogin: (A) => CheckLogin(A),
  DownloadRequiredFiles: (A) => Game.DownloadRequiredFiles(A),
  CheckIntegrity: (A) => Game.CheckIntegrity(A),
  LaunchGame: (A) => Game.LaunchGame(A),
  IsGameRunning: () => Game.IsGameRunning(),
  StopGame: () => Game.StopGame().then(() => true),
  UninstallGame: (A) => Game.UninstallGame(Text(A.Path)),
  PickBuildInstallFolder: () => Game.PickFolder("Choose Build Install Folder"),
  PickAndValidateInstallFolder: () => Game.PickAndValidateInstallFolder(),
  IsBuildInstalled: (A) => Game.IsBuildInstalled(Text(A.Path)),
  GetBuildSplash: (A) => Game.GetBuildSplash(Text(A.Path)),
  DownloadBuild: (A) => Game.DownloadBuild(Text(A.Path)).then(() => true),
  PauseBuildDownload: () => invoke("pause_build").then(() => true),
  ResumeBuildDownload: () => invoke("resume_build").then(() => true),
  CancelBuildDownload: () => invoke("cancel_build").then(() => true),
  OpenUrl: (A) => OpenExternal(Text(A.Url)).then(() => true),
  FetchRemotePage: (A) => FetchRemotePage(Text(A.Url)),
  FetchImage: (A) => FetchImage(Text(A.Url)),
  FetchPlayerCount: () => FetchPlayerCount(),
  ResolveDialog: (A) => ResolveDialog(Number(A.Id), Boolean(A.Confirmed)),
  MinimizeWindow: () => getCurrentWindow().minimize(),
  CloseWindow: () => getCurrentWindow().close(),
  ShowWindow: () => getCurrentWindow().show(),
  BeginDrag: () => getCurrentWindow().startDragging(),
  EndDrag: () => undefined,
};

function ToError(Reason: unknown): Error {
  return Reason instanceof Error ? Reason : new Error(String(Reason));
}

export function IsTauri(): boolean {
  return "__TAURI_INTERNALS__" in window;
}

export function InstallTauriBridge(): void {
  window.Evora = {
    Invoke: <Result,>(Method: string, Arguments?: Args) => {
      const Handler = Methods[Method];
      if (!Handler) return Promise.reject(new Error(`Unknown bridge method: ${Method}`));
      return Promise.resolve()
        .then(() => Handler(Arguments ?? {}))
        .catch((Reason) => Promise.reject(ToError(Reason))) as Promise<Result>;
    },

    Listen: <Payload,>(Event: string, Handler: (Payload: Payload) => void) => {
      const StopLocal = ListenLocal(Event, Handler as (Payload: unknown) => void);
      let StopNative: (() => void) | undefined;
      let Disposed = false;

      void listen<Payload>(Event, (Message) => Handler(Message.payload)).then((Unlisten) => {
        if (Disposed) Unlisten();
        else StopNative = Unlisten;
      });

      return () => {
        Disposed = true;
        StopLocal();
        StopNative?.();
      };
    },
  };

  document.addEventListener("click", (Event) => {
    const Anchor = (Event.target as HTMLElement | null)?.closest?.("a[href]") as HTMLAnchorElement | null;
    if (!Anchor || !/^https?:\/\//i.test(Anchor.href) || Anchor.href.startsWith(window.location.origin)) return;
    Event.preventDefault();
    void OpenExternal(Anchor.href);
  });
}
