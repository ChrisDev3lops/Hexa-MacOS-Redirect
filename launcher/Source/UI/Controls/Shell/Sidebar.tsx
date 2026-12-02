import { useEffect, useRef, useState } from "react";
import { AnimatePresence, LayoutGroup, motion } from "framer-motion";
import { Pages, type PageId } from "../../../Core/Configuration/PageDefinitions";
import { BrandLogo } from "../../../Core/Configuration/Assets";
import { OpenUrl } from "../../../Core/Bridge/Bridge";
import { PlayClick } from "../../../Core/Services/SoundEffects";
import { Project } from "../../../Core/Services/ProjectStore";

interface SidebarProps {
  ActivePage: PageId;
  OnNavigate: (Page: PageId) => void;
  Username: string;
  SkinUrl: string;
  OnLogout: () => void;
}

export function Sidebar({ ActivePage, OnNavigate, Username, SkinUrl, OnLogout }: SidebarProps) {
  const [ProfileMenuOpen, SetProfileMenuOpen] = useState(false);
  const [SignOutConfirming, SetSignOutConfirming] = useState(false);
  const ProfileRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!ProfileMenuOpen) return;
    const HandleOutsideClick = (Event: MouseEvent) => {
      if (Event.target instanceof Node && !ProfileRef.current?.contains(Event.target)) {
        SetProfileMenuOpen(false);
        SetSignOutConfirming(false);
      }
    };
    document.addEventListener("mousedown", HandleOutsideClick);
    return () => document.removeEventListener("mousedown", HandleOutsideClick);
  }, [ProfileMenuOpen]);

  function Navigate(Page: PageId) {
    PlayClick();
    OnNavigate(Page);
  }

  return (
    <nav className="app-sidebar">
      <button className="app-sidebar-brand" type="button" aria-label={Project().Name} onClick={() => Navigate("play")}>
        <img src={BrandLogo} alt="" />
      </button>
      <LayoutGroup>
        <div className="app-sidebar-nav" data-tour="nav-group">
          {Pages.map((Page) => (
            <button
              key={Page.Id}
              type="button"
              className={`app-sidebar-item ${Page.Id === ActivePage ? "active" : ""}`}
              data-tour={Page.Id === "settings" ? "settings-button" : `nav-${Page.Id}`}
              aria-label={Page.Label}
              title={Page.Label}
              onClick={() => Navigate(Page.Id)}
            >
              {Page.Id === ActivePage && (
                <motion.span layoutId="nav-active" className="nav-active-bg" transition={{ type: "spring", stiffness: 520, damping: 38 }} />
              )}
              <span className="nav-icon">
                <Page.Icon size={20} />
              </span>
            </button>
          ))}
        </div>
      </LayoutGroup>
      <div className="app-sidebar-footer" ref={ProfileRef} data-tour="profile-menu">
        <button
          className="app-sidebar-profile"
          type="button"
          aria-label="Open player menu"
          aria-expanded={ProfileMenuOpen}
          onClick={() => { PlayClick(); SetProfileMenuOpen((Open) => !Open); SetSignOutConfirming(false); }}
        >
          {SkinUrl ? <img src={SkinUrl} alt={Username || "Player"} /> : <span>{(Username || "P").charAt(0).toUpperCase()}</span>}
        </button>
        <AnimatePresence>
          {ProfileMenuOpen && (
            <motion.div
              className="frame-player-menu app-sidebar-menu"
              initial={{ opacity: 0, x: -6, scale: 0.96 }}
              animate={{ opacity: 1, x: 0, scale: 1 }}
              exit={{ opacity: 0, x: -4, scale: 0.97 }}
              transition={{ duration: 0.16, ease: [0.16, 1, 0.3, 1] }}
            >
              <div className="app-sidebar-menu-user">{Username || "Player"}</div>
              <button className="frame-support-button" type="button" onClick={() => { PlayClick(); SetProfileMenuOpen(false); void OpenUrl(Project().SupportServerURL); }}><span className="material-symbols-outlined">help</span><span>Support</span><span className="material-symbols-outlined">open_in_new</span></button>
              <button type="button" onClick={() => { PlayClick(); if (SignOutConfirming) { SetProfileMenuOpen(false); OnLogout(); return; } SetSignOutConfirming(true); }}>
                <span className="material-symbols-outlined frame-logout-icon">logout</span>{SignOutConfirming ? "Are You Sure?" : "Sign Out"}
              </button>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </nav>
  );
}
