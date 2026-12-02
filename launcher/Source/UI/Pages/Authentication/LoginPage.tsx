import { useState } from "react";
import { Invoke } from "../../../Core/Bridge/Bridge";
import { PlayClick } from "../../../Core/Services/SoundEffects";
import { BrandLogo } from "../../../Core/Configuration/Assets";
import { Project } from "../../../Core/Services/ProjectStore";
import { IsSuccessStatus, MessageForStatus } from "../../../Core/Configuration/LoginMessages";
import { CheckLogin } from "../../../Content/API/Authentication/LoginEndpoint";
import { Frame } from "../../Controls/Shell/Frame";
import { AmbientBackground } from "../../Controls/Shell/AmbientBackground";
import type { LoginScreenProps } from "../../../Types/Authentication";

export type { LoggedInAccount } from "../../../Types/Authentication";

interface SavedAccount {
  Email: string;
  Password: string;
}

const GuestDomain = "evora.local";

function NewGuest(): SavedAccount {
  const Id = crypto.randomUUID().replace(/-/g, "").slice(0, 8);
  return { Email: `player${Id}@${GuestDomain}`, Password: crypto.randomUUID() };
}

async function SavedOrNewAccount(): Promise<SavedAccount> {
  const Saved = await Invoke<Partial<SavedAccount>>("LoadSettings").catch(() => ({}) as Partial<SavedAccount>);
  if (Saved.Email && Saved.Password) return { Email: Saved.Email, Password: Saved.Password };
  return NewGuest();
}

export function LoginPage({ InitialStatus = "", OnLoggedIn }: LoginScreenProps) {
  const [Submitting, SetSubmitting] = useState(false);
  const [Message, SetMessage] = useState(MessageForStatus(InitialStatus));

  async function Continue() {
    PlayClick();
    SetSubmitting(true);
    SetMessage("");

    try {
      const Account = await SavedOrNewAccount();
      const Response = await CheckLogin(Account.Email, Account.Password, true);

      if (!IsSuccessStatus(Response.Status)) {
        SetMessage(MessageForStatus(Response.Status));
        SetSubmitting(false);
        return;
      }

      OnLoggedIn({
        Email: Response.Email ?? Account.Email,
        Password: Account.Password,
        Username: Response.Username ?? "Player",
        SkinUrl: Response.Skin ?? "",
        RememberMe: true,
      });
    } catch (Error) {
      SetMessage(String(Error));
      SetSubmitting(false);
    }
  }

  return (
    <main className="login-screen" onContextMenu={(Event) => Event.preventDefault()}>
      <Frame />
      <AmbientBackground />

      <section className="login-panel">
        <div className="login-box">
          <div className="logo-container">
            <div className="logo">
              <img src={BrandLogo} alt={Project().Name} />
            </div>
            <h1 className="welcome-text">{Project().Name}</h1>
            <p className="subtitle">Press continue to start playing</p>
          </div>

          <button className="login-button" type="button" disabled={Submitting} onClick={() => void Continue()}>
            {Submitting ? <span className="spinner" /> : "Continue"}
          </button>

          {Message && <p className="form-message error">{Message}</p>}
        </div>
      </section>
    </main>
  );
}
