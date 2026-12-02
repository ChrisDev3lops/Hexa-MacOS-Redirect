import { invoke } from "@tauri-apps/api/core";
import { Definitions, EvoraApiURL, ProjectDefinitions } from "./Definitions";
import { ShowSimpleDialog } from "./Dialogs";
import { ApplySettings, Settings } from "./Settings";

const AllowedPages = ["/Itemshop/", "/leaderboard", "/ServerStatus/", "/api/"].map((Path) => `${Definitions.BaseURL}${Path}`).concat(`${EvoraApiURL}/evora/`);

const LauncherSessionId = crypto.randomUUID();

interface ApiResponse {
  Status: string;
  Username?: string;
  Email?: string;
  Skin?: string;
}

function Is(Status: string | undefined, Expected: string): boolean {
  return (Status ?? "").toLowerCase() === Expected.toLowerCase();
}

export function FetchRemotePage(Url: string): Promise<string> {
  if (!AllowedPages.some((Allowed) => Url.startsWith(Allowed))) return Promise.reject(new Error("Unsupported service URL"));
  return invoke<string>("fetch_text", { url: Url });
}

export function FetchImage(Url: string) {
  return invoke<{ Data: string; Mime: string } | null>("fetch_image", { url: Url });
}

async function SendHeartbeat(): Promise<void> {
  const Username = (await Settings()).Username ?? "";
  await invoke<string>("post_form", {
    url: `${EvoraApiURL}/evora/heartbeat`,
    form: { sessionId: LauncherSessionId, username: Username },
    headers: { "X-Launcher-Version": Definitions.CurrentVersion },
  }).catch(() => undefined);
}

export async function FetchPlayerCount(): Promise<number> {
  await SendHeartbeat();
  const Payload = JSON.parse(await invoke<string>("fetch_text", { url: `${EvoraApiURL}/evora/players` }));
  const Amount = Payload?.Amount;
  if (typeof Amount !== "number") throw new Error("Player count response was invalid");
  return Amount;
}

async function Authenticate(Email: string, Password: string): Promise<ApiResponse> {
  const Fail = async (Message: string, Title: string): Promise<ApiResponse> => {
    await ShowSimpleDialog(Message, Title);
    return { Status: "Error" };
  };

  try {
    const Body = await invoke<string>("post_form", {
      url: `${EvoraApiURL}/evora/login`,
      form: { email: Email, password: Password },
      headers: { "X-Launcher-Version": Definitions.CurrentVersion },
    });

    if (!Body.trim())
      return Fail(
        "Please check your network connection or try again later. Make sure you're on a stable network without a VPN, mobile cellular data, or any network restrictions like firewalls or proxy settings that could interfere.",
        "Network Connection Error",
      );

    const Response = JSON.parse(Body) as ApiResponse | null;
    if (!Response) return Fail("Empty or invalid response from server.", "Login Error");

    if (Is(Response.Status, "Success"))
      await ApplySettings({ Username: Response.Username ?? "", Email: Response.Email ?? "", SkinUrl: Response.Skin ?? "" });

    return Response;
  } catch (Error) {
    return Fail(String((Error as Error)?.message ?? Error), "Login Error");
  }
}

export async function CheckLogin(Args: Record<string, unknown>): Promise<ApiResponse> {
  const Email = String(Args.Email ?? "");
  const Password = String(Args.Password ?? "");
  (await Settings()).RememberMe = Boolean(Args.RememberMe);

  const Response = await Authenticate(Email, Password);

  if (Is(Response.Status, "Success")) await ApplySettings({ Email, Password });
  if (Is(Response.Status, "Outdated"))
    void ShowSimpleDialog(`Your launcher is out of date. Download the latest version from [here](${ProjectDefinitions.DownloadLauncherURL}) to continue playing.`, "Launcher Outdated", "warning");
  if (Is(Response.Status, "Banned")) void ShowSimpleDialog("This account has been banned. Contact support if you believe this is a mistake.", "Account Banned");

  return Response;
}
