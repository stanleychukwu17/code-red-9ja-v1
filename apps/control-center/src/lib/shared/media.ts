/**
 * Uses Cloudflare Image Transformations for grid thumbnails on free9ja.com CDN URLs.
 */
export function getCloudflareThumbnailUrl(url: string, width = 400): string {
  try {
    const parsed = new URL(url);
    const isFree9jaCdn = parsed.hostname === "free9ja.com" || parsed.hostname.endsWith(".free9ja.com");
    const isPdf = parsed.pathname.toLowerCase().endsWith(".pdf");
    if (!isFree9jaCdn || isPdf || parsed.pathname.startsWith("/cdn-cgi/image/")) {
      return url;
    }
    return `${parsed.origin}/cdn-cgi/image/format=auto,width=${width},quality=75${parsed.pathname}${parsed.search}`;
  } catch {
    return url;
  }
}
