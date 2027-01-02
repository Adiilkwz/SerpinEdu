// Address of the YouTube or Vimeo player for the link of a video lesson (FR-LRN-04), or
// null if the link has no video ID. The API accepts only links of these two sites.
export function playerUrl(link: string): string | null {
  if (!URL.canParse(link)) {
    return null;
  }
  const url = new URL(link);
  const host = url.hostname.replace(/^(www|m|player)\./, "");
  const path = url.pathname.split("/").filter(Boolean);

  if (host === "vimeo.com") {
    // vimeo.com/<id>, vimeo.com/<id>/<key of an unlisted video>, player.vimeo.com/video/<id>?h=<key>
    const position = path.findIndex((part) => /^\d+$/.test(part));
    if (position === -1) {
      return null;
    }
    const key = url.searchParams.get("h") ?? path[position + 1];
    return `https://player.vimeo.com/video/${path[position]}${key ? `?h=${encodeURIComponent(key)}` : ""}`;
  }
  if (host === "youtu.be" || host === "youtube.com" || host === "youtube-nocookie.com") {
    // youtu.be/<id>, youtube.com/watch?v=<id>, youtube.com/embed/<id>, also /shorts/ and /live/
    const inPath = ["embed", "shorts", "live"].includes(path[0]) ? path[1] : url.searchParams.get("v");
    const id = host === "youtu.be" ? path[0] : inPath;
    return id && /^[\w-]+$/.test(id) ? `https://www.youtube-nocookie.com/embed/${id}` : null;
  }
  return null;
}
