// Intentionally no load() here: this route now has its own +page.svelte ("All Riders"),
// so it must not redirect away. (It used to redirect to /admin/fleet/live-map before that
// page existed -- that was the bug where the "All Riders" nav item just opened the live map.)
