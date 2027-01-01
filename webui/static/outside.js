// Hands links that leave the app to the system's browser, through the server.
//
// The desktop app's web view has no second window for target="_blank": on macOS
// such a click does nothing. Loaded only where Options.OpenURL is set.
(function () {
  "use strict";

  document.addEventListener("click", function (evt) {
    var link = evt.target.closest('a[target="_blank"]');
    if (!link) return;
    evt.preventDefault();
    fetch("/open", { method: "POST", body: new URLSearchParams({ url: link.href }) });
  });
})();
