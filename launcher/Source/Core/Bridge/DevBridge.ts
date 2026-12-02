const DevProject = {
  Name: "Evora",
  Chapter: "2",
  Season: "7",
  Build: "17.50",
  ContentLevel: "17388565",
  CurrentVersion: "1.0.0",
  Discord: "",
  TikTok: "",
  DonationsURL: "",
  SupportServerURL: "",
  CreateAccountURL: "",
  DownloadBuildURL: "",
  ServerStatusURL: "",
  PlaylistNamesURL: "",
  ItemShopURL: "",
  LeaderboardURL: "",
  GitHub_Juri: "",
  GitHub_Greenwood: "",
  GitHub_Zynix: "",
  GitHub_Abstract: "",
};

const DevSettings = {
  Email: "player@evora.dev",
  Password: "dev",
  Username: "EvoraPlayer",
  SkinUrl: "",
  FortnitePath: "",
  Theme: "default",
  IsSoundEnabled: false,
  IsLiquidGlassEnabled: true,
  RememberMe: true,
};

const Responses: Record<string, unknown> = {
  GetProjectInfo: DevProject,
  LoadSettings: DevSettings,
  CheckLogin: { Status: "Success", Username: DevSettings.Username, Email: DevSettings.Email, Skin: "" },
  FetchPlayerCount: 128,
  FetchRemotePage: "",
  FetchImage: null,
  GetBuildSplash: null,
  PickBuildInstallFolder: null,
  PickAndValidateInstallFolder: null,
  IsBuildInstalled: false,
  IsGameRunning: false,
  CheckIntegrity: true,
};

export function InstallDevBridge(): void {
  if (window.Evora) return;
  window.Evora = {
    Invoke: <Result,>(Method: string) => Promise.resolve((Method in Responses ? Responses[Method] : true) as Result),
    Listen: () => () => {},
  };
}
