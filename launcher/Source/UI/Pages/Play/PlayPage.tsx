import { useEffect, useState } from "react";
import { LeaderStats } from "../../../Core/Configuration/LeaderboardStats";
import { FetchPlayer } from "../../../Core/Services/LeaderboardApi";
import type { LeaderEntry } from "../../../Types/Leaderboard";
import type { PageId } from "../../../Core/Configuration/PageDefinitions";
import { UseDots } from "../../../Core/Hooks/UseDots";
import { UseItemShop } from "../../../Core/Hooks/UseItemShop";
import { HeroCharacters, HomeBackground, PlayCardArt } from "../../../Core/Configuration/Assets";
import { Project } from "../../../Core/Services/ProjectStore";
import { PlayClick } from "../../../Core/Services/SoundEffects";
import { PlayGlyph, SpinnerGlyph, StopGlyph } from "../../Controls/Icons/PlayIcons";
import type { LaunchButton } from "../../../Core/Hooks/UseLaunchButton";

const FeaturedCount = 2;
const CarouselInterval = 5000;

interface PlayProps {
  Username: string;
  SelectedFolder: string;
  Downloading: boolean;
  Launch: LaunchButton;
  PlayerCount: number | null;
  OnNavigate?: (Page: PageId) => void;
}

function UsePlayerStats(Username: string): LeaderEntry | null {
  const [Stats, SetStats] = useState<LeaderEntry | null>(null);

  useEffect(() => {
    let Active = true;
    SetStats(null);
    if (Username) void FetchPlayer(Username).then((Row) => Active && SetStats(Row)).catch(() => undefined);
    return () => { Active = false; };
  }, [Username]);

  return Stats;
}

export function PlayPage({ Username, SelectedFolder, Downloading, Launch, OnNavigate }: PlayProps) {
  const Busy = Launch.Launching && !Launch.Failed;
  const Dots = UseDots(Busy);
  const Shop = UseItemShop();
  const AllItems = Shop.Sections.flatMap((Section) => Section.Items);
  const [Offset, SetOffset] = useState(0);

  useEffect(() => {
    if (AllItems.length <= FeaturedCount) return;
    const Interval = setInterval(() => SetOffset((Current) => (Current + FeaturedCount) % AllItems.length), CarouselInterval);
    return () => clearInterval(Interval);
  }, [AllItems.length]);

  const Featured = AllItems.length <= FeaturedCount
    ? AllItems
    : Array.from({ length: FeaturedCount }, (_, Index) => AllItems[(Offset + Index) % AllItems.length]);
  const PageCount = Math.ceil(AllItems.length / FeaturedCount);
  const CurrentPage = Math.floor(Offset / FeaturedCount) % Math.max(PageCount, 1);
  const Stats = UsePlayerStats(Username);

  function PlayFromLibrary() {
    if (SelectedFolder) Launch.Launch();
    else Navigate("downloads");
  }

  function Navigate(Page: PageId) {
    PlayClick();
    OnNavigate?.(Page);
  }

  return (
    <div className="evora-home">
      <div className="evora-home-top">
      <div className="evora-hero" data-tour="home-hero">
        <img className="evora-hero-media" src={HomeBackground} alt="" aria-hidden="true" />
        <div className="evora-hero-shade" aria-hidden="true" />
        <div className="evora-hero-copy">
          <span className="evora-eyebrow">Chapter {Project().Chapter} · Season {Project().Season}</span>
          <h2 className="evora-gradient-text">{Project().Name}</h2>
        </div>
      </div>
        <section className="evora-card evora-player-card">
          <div className="evora-player-stats">
            {LeaderStats.map((Stat) => {
              const Value = Stats ? Number((Stats as unknown as Record<string, unknown>)[Stat.Key] ?? 0) : null;
              return (
                <div className="evora-player-stat" key={Stat.Key}>
                  <img src={Stat.Icon} alt="" aria-hidden="true" />
                  <strong>{Value === null ? "—" : Value.toLocaleString()}</strong>
                  <span>{Stat.Label}</span>
                </div>
              );
            })}
          </div>
          <img className="evora-hero-characters" src={HeroCharacters} alt="" aria-hidden="true" />
          {Username && <span className="evora-hero-username">{Username}</span>}
        </section>
      </div>

      <div className="evora-home-row">
        <section className="evora-card evora-shop-card">
          <button className="evora-card-title" type="button" onClick={() => Navigate("shop")}>
            <span className="material-symbols-outlined">shopping_bag</span>
            Item Shop
          </button>
          <div className="evora-shop-items">
            {Featured.length > 0 ? (
              Featured.map((Item) => (
                <button key={`${Offset}-${Item.Name}-${Item.Href}`} className="evora-shop-item" type="button" onClick={() => Navigate("shop")}>
                  {Item.Image && <img src={Item.Image} alt="" loading="lazy" />}
                  <span className="evora-shop-item-info">
                    <strong>{Item.Name}</strong>
                    <span>{Item.Price.toLocaleString()} V-Bucks</span>
                  </span>
                </button>
              ))
            ) : (
              <div className="evora-empty">
                {Shop.Status === "loading" ? "Loading the latest rotation..." : "Item shop is not available right now."}
              </div>
            )}
          </div>
          {PageCount > 1 && (
            <div className="evora-shop-dots" aria-hidden="true">
              {Array.from({ length: PageCount }, (_, Index) => (
                <button key={Index} type="button" className={Index === CurrentPage ? "active" : ""} onClick={() => SetOffset(Index * FeaturedCount)} />
              ))}
            </div>
          )}
        </section>

        <section className="evora-card evora-play-card">
          <img className="evora-play-art" src={PlayCardArt} alt="" aria-hidden="true" />
          <div className="evora-play-shade" aria-hidden="true" />
          <div className="evora-play-overlay">
          {Launch.GameRunning ? (
            <button className="evora-play-button" disabled={Launch.Stopping} onClick={() => void Launch.Stop()}>
              <StopGlyph />
              {Launch.Stopping ? "Closing" : "Close game"}
            </button>
          ) : (
            <button className="evora-play-button" data-tour="play-button" disabled={Busy || Downloading} onClick={PlayFromLibrary}>
              {Busy ? <SpinnerGlyph /> : <PlayGlyph />}
              <span>
                {Launch.Label === "Launch" || Launch.Label === "No Build Found" ? "Play" : Launch.Label}
                {Busy && <span className="play-now-dots">{Dots}</span>}
              </span>
            </button>
          )}
          </div>
        </section>
      </div>
    </div>
  );
}
