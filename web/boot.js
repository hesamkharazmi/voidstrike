// Boot loader for the Ebitengine WebAssembly build.
// Ebitengine creates its own full-window canvas; we only handle the overlay.
(() => {
  const boot = document.getElementById("boot");
  const status = document.getElementById("status");
  const failure = document.getElementById("failure");
  const failureLead = document.getElementById("failure-lead");
  const retry = document.getElementById("retry");
  const bar = document.querySelector(".bar");

  const setStatus = (text) => {
    if (status) status.textContent = text;
  };

  const hideBoot = () => {
    if (boot) boot.classList.add("hidden");
  };

  // Keep the loading screen up and explain the problem instead of leaving the
  // visitor with a blank page and a wall of console errors.
  const showFailure = (title, lead) => {
    setStatus(title);
    if (lead && failureLead) failureLead.textContent = lead;
    if (failure) failure.hidden = false;
    if (bar) bar.classList.add("failed");
    if (boot) boot.classList.remove("hidden");
  };

  if (retry) {
    retry.addEventListener("click", () => window.location.reload());
  }

  if (typeof Go === "undefined") {
    showFailure("wasm_exec.js failed to load", "Reload the page or check your connection.");
    return;
  }
  if (typeof WebAssembly === "undefined") {
    showFailure("WebAssembly is not supported", "Use a current version of Chrome, Edge, Firefox or Safari.");
    return;
  }

  // Ebitengine's web renderer requires WebGL2. Probe it before starting so a
  // missing/disabled GPU does not crash the Go runtime with repeated resume
  // errors.
  const hasWebGL2 = () => {
    try {
      const probe = document.createElement("canvas");
      const gl = probe.getContext("webgl2");
      if (!gl) return false;
      const lose = gl.getExtension("WEBGL_lose_context");
      if (lose) lose.loseContext();
      return true;
    } catch {
      return false;
    }
  };

  if (!hasWebGL2()) {
    showFailure(
      "WebGL2 is not available",
      "VoidStrike needs WebGL2 to draw the game. The browser could not create a WebGL2 context.",
    );
    return;
  }

  const go = new Go();
  const wasmURL = "game.wasm";

  const waitForCanvas = (tries) => {
    if (document.querySelector("canvas")) {
      hideBoot();
      setStatus("ready");
      return;
    }
    if (tries > 180) return; // about 3 seconds; the exit handler reports failure
    window.setTimeout(() => waitForCanvas(tries + 1), 16);
  };

  const start = async () => {
    try {
      setStatus("loading game engine…");
      const response = await fetch(wasmURL, { cache: "no-cache" });
      if (!response.ok) throw new Error(`HTTP ${response.status} for ${wasmURL}`);
      setStatus("compiling game…");

      let instance;
      if (WebAssembly.instantiateStreaming) {
        try {
          const result = await WebAssembly.instantiateStreaming(response.clone(), go.importObject);
          instance = result.instance;
        } catch (streamErr) {
          // Some static hosts do not serve application/wasm; fall back to bytes.
          const bytes = await response.arrayBuffer();
          const result = await WebAssembly.instantiate(bytes, go.importObject);
          instance = result.instance;
        }
      } else {
        const bytes = await response.arrayBuffer();
        const result = await WebAssembly.instantiate(bytes, go.importObject);
        instance = result.instance;
      }

      setStatus("engaging…");

      let exitCode = 0;
      go.exit = (code) => {
        exitCode = code;
      };

      const running = go.run(instance);
      waitForCanvas(0);

      // The program runs until the tab closes or the renderer aborts. If it
      // exits with an error, stop the runtime's event callbacks from calling
      // _resume and show the failure overlay.
      running
        .then(() => {
          if (exitCode === 0) return;
          go._resume = () => {};
          showFailure(
            "The renderer could not start",
            "The browser accepted WebGL2 but the game engine failed to initialise. " +
              "Try enabling hardware acceleration or another browser.",
          );
        })
        .catch((err) => {
          console.error(err);
          go._resume = () => {};
          showFailure("The renderer could not start", String(err && err.message ? err.message : err));
        });
    } catch (err) {
      console.error(err);
      showFailure("Failed to start", `Could not load the game: ${err.message}`);
    }
  };

  start();
})();
