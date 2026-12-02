export const EvoraApiURL = "http://127.0.0.1:3551";

export const Definitions = {
  CurrentVersion: "2.0.0",
  BaseURL: "https://services.eonfn.net",
  CDN_URL: "https://cdn.eonfn.dev",
  AC_CDN_URL: "https://cdn.cobalt.ac",
  EnableAnticheat: true,
  BuildPageURL: "https://fortforge.co.uk/download/895e2220-bf49-4ea4-a8db-a52ff699af73/build?brand=eon",
  BuildArchivePattern: "https://dl\\.fortforge\\.co\\.uk/t/[^\"']+\\?[^\"']*download=1[^\"']*",
  DownloadMessage: "Downloading Required Files",
};

export const ProjectDefinitions = {
  Name: "Evora",
  Anticheat: "Cobalt",
  Chapter: "2",
  Season: "7",
  Build: "17.50",
  ContentLevel: "17388565",
  Discord: "https://discord.gg/EonFN",
  TikTok: "https://www.tiktok.com/@Project.EonFN",
  GitHub_Juri: "https://github.com/Jurij15",
  GitHub_Greenwood: "https://github.com/EonOGFN",
  GitHub_Zynix: "https://github.com/uhzynix",
  GitHub_Abstract: "https://github.com/absrtc",
  DownloadBuildURL: "https://services.eonfn.net/build/download",
  DownloadLauncherURL: "https://services.eonfn.net/launcher/download",
  DonationsURL: "https://shop.eonfn.net",
  ServerStatusURL: `${EvoraApiURL}/evora/servers`,
  PlaylistNamesURL: "https://services.eonfn.net/ServerStatus/script.js",
  ItemShopURL: `${EvoraApiURL}/evora/shop`,
  LeaderboardURL: "https://services.eonfn.net/leaderboard",
  SupportServerURL: "https://services.eonfn.net/support",
  CreateAccountURL: "https://services.eonfn.net/account/create",
};

export function GetProjectInfo() {
  const { Anticheat: _Anticheat, DownloadLauncherURL: _Launcher, ...Info } = ProjectDefinitions;
  return { ...Info, CurrentVersion: Definitions.CurrentVersion };
}
