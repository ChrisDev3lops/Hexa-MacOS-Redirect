import { Minus, X } from "lucide-react";
import { BeginDrag, CloseWindow, MinimizeWindow } from "../../../Core/Bridge/Bridge";
import { PlayClick } from "../../../Core/Services/SoundEffects";
import { Project } from "../../../Core/Services/ProjectStore";
import { Pages, type PageId } from "../../../Core/Configuration/PageDefinitions";

interface FrameProps {
  ActivePage?: PageId;
  CanGoBack?: boolean;
  CanGoForward?: boolean;
  OnGoBack?: () => void;
  OnGoForward?: () => void;
  PlayerCount?: number | null;
}

export function Frame({ ActivePage, CanGoBack = false, CanGoForward = false, OnGoBack, OnGoForward, PlayerCount = null }: FrameProps) {
  const PageLabel = Pages.find((Page) => Page.Id === ActivePage)?.Label;

  return (
    <div className={`window-header${ActivePage ? " window-header-shell" : ""}`}>
      <div className="window-drag-region" onPointerDown={BeginDrag} />
      {ActivePage && <div className="frame-tab-arrows" aria-label="Page navigation">
        <button className="frame-tab-arrow" type="button" aria-label="Previous page" disabled={!CanGoBack} onClick={() => { PlayClick(); OnGoBack?.(); }}>
          <span className="material-symbols-outlined">chevron_left</span>
        </button>
        <button className="frame-tab-arrow" type="button" aria-label="Next page" disabled={!CanGoForward} onClick={() => { PlayClick(); OnGoForward?.(); }}>
          <span className="material-symbols-outlined">chevron_right</span>
        </button>
      </div>}
      <div className="frame-title">{PageLabel ?? `${Project().Name} Launcher`}</div>
      <div className="frame-right-actions">
        {ActivePage && <>
          <div className="frame-player-status" aria-label={`${PlayerCount ?? "..."} Players Online`}>
            <span className="online-dot" />
            <strong>{PlayerCount ?? "..."}</strong>
            <span>Players Online</span>
          </div>
          <span className="frame-actions-divider" aria-hidden="true" />
        </>}
        <div className="window-controls-shell">
          <button className="frame-control" aria-label="Minimize" onClick={() => { PlayClick(); void MinimizeWindow(); }}>
            <Minus size={13} strokeWidth={2.25} />
          </button>
          <button className="frame-control frame-control-close" aria-label="Close" onClick={() => { PlayClick(); void CloseWindow(); }}>
            <X size={13} strokeWidth={2.25} />
          </button>
        </div>
      </div>
    </div>
  );
}
