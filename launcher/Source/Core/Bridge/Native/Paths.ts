function Separator(Base: string): string {
  return Base.includes("\\") ? "\\" : "/";
}

export function Join(Base: string, ...Parts: string[]): string {
  const Sep = Separator(Base);
  return [Base.replace(/[\\/]+$/, ""), ...Parts].join(Sep);
}

export function Parent(Path: string): string | null {
  const Trimmed = Path.replace(/[\\/]+$/, "");
  const Index = Math.max(Trimmed.lastIndexOf("/"), Trimmed.lastIndexOf("\\"));
  if (Index <= 0) return Index === 0 ? Trimmed.slice(0, 1) : null;
  const Result = Trimmed.slice(0, Index);
  return /^[A-Za-z]:$/.test(Result) ? `${Result}\\` : Result;
}

export function IsWindows(): boolean {
  return navigator.userAgent.includes("Windows");
}
