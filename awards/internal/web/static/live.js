// make awards-dev-live only: the server says which run it is; when the stream comes back from another run (the
// watcher rebuilt and restarted it after a change), the page reloads, keeping where it was scrolled.
let first = null;
const at = sessionStorage.getItem("live-y");
if (at) {
  sessionStorage.removeItem("live-y");
  addEventListener("load", () => scrollTo(0, +at));
}
const es = new EventSource("/dev/live");
es.onmessage = (e) => {
  if (first === null) first = e.data;
  else if (e.data !== first) {
    sessionStorage.setItem("live-y", String(scrollY));
    location.reload();
  }
};
