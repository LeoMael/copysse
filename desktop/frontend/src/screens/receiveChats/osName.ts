// El sistema del equipo de origen en palabras ("linux/amd64" → "Linux").
const NAMES: Record<string, string> = { linux: "Linux", darwin: "macOS", windows: "Windows", freebsd: "FreeBSD" };

export function osName(goos: string): string {
  const id = goos.split("/")[0]?.toLowerCase() ?? "";
  return NAMES[id] ?? goos;
}
