const TextureRoot = "/Content/Texture";

export const BrandLogo = `${TextureRoot}/Branding/Evora.png`;
export const SplashArt = `${TextureRoot}/UI/Backgrounds/SplashArt.png`;
export const HeroBanner = `${TextureRoot}/UI/Backgrounds/BannerSplash.png`;

export const StatIcons = {
  Kills: `${TextureRoot}/UI/Stats/Kills.png`,
  Wins: `${TextureRoot}/UI/Stats/Wins.png`,
  Hype: `${TextureRoot}/UI/Stats/Hype.png`,
} as const;

export const TrailerSources = [`${TextureRoot}/UI/Trailers/TrailerMain.mp4`, `${TextureRoot}/UI/Trailers/TrailerAlt.mp4`];

export function ServiceIcon(Name: string): string {
  return `${TextureRoot}/Icons/${Name}`;
}
export const HomeBackground = `${TextureRoot}/UI/Backgrounds/HomeBanner.png`;
export const HeroCharacters = `${TextureRoot}/UI/Backgrounds/HeroCharacters.png`;
export const PlayCardArt = `${TextureRoot}/UI/Backgrounds/PlayCard.jpg`;
