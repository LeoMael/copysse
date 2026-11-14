/** Solo se abren o se muestran como enlace las URL https:// bien formadas. */
export function isHttpsUrl(url: string): boolean {
  try {
    return new URL(url).protocol === "https:";
  } catch {
    return false;
  }
}
