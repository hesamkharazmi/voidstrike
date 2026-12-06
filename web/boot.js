// Boot loader for the Ebitengine WebAssembly build.
// Ebitengine creates its own full-window canvas; we only handle the overlay.
(() => {
  const boot = document.getElementById("boot");
  const status = document.getElementById("status");

  const setStatus = (text) => {
    if (status) status.textContent = text;
  };

  const hideBoot = () => {
    if (boot) boot.classList.add("hidden");
  };

  if (typeof Go === "undefined") {
    setStatus("wasm_exec.js failed to load");
    return;
  }
  if (typeof WebAssembly === "undefined") {
    setStatus("this browser does not support webassembly");
    return;
  }

  const go = new Go();
  const wasmURL = "game.wasm";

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
      go.run(instance);
      // The canvas is appended synchronously during go.run.
      requestAnimationFrame(() => {
        setTimeout(() => {
          hideBoot();
          setStatus("ready");
        }, 450);
      });
    } catch (err) {
      console.error(err);
      setStatus(`failed to start: ${err.message}`);
    }
  };

  start();
})();
