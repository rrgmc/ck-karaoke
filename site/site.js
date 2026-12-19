// Points each download link at its file in the latest release. The file names
// carry the version, so the page cannot hold them. Until this runs, or if it
// fails, every link opens the releases page.
(async () => {
  const response = await fetch(
    "https://api.github.com/repos/rrgmc/ck-karaoke/releases/latest",
    { headers: { Accept: "application/vnd.github+json" } },
  );
  if (!response.ok) return;
  const release = await response.json();
  const version = release.tag_name.replace(/^v/, "");
  const urls = new Map(release.assets.map((a) => [a.name, a.browser_download_url]));

  for (const link of document.querySelectorAll("a[data-file]")) {
    const url = urls.get(link.dataset.file.replace("{version}", version));
    if (url) link.href = url;
  }
  for (const label of document.querySelectorAll("[data-version]")) {
    label.textContent = label.dataset.version.replace("{version}", version);
    label.hidden = false;
  }
})().catch(() => {});
