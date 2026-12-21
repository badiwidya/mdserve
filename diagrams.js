(() => {
  const blocks = [...document.querySelectorAll('pre > code.language-mermaid')];
  if (!blocks.length) return;

  const theme = document.currentScript.dataset.theme;
  const dark = matchMedia('(prefers-color-scheme: dark)');
  let active;
  function render() {
    active?.remove();
    const frame = document.createElement('iframe');
    active = frame;
    frame.hidden = true;
    frame.sandbox = 'allow-scripts';
    frame.srcdoc = `<!doctype html>
      <script src="/_mdserve/assets/mermaid.min.js"></script>
      <script src="/_mdserve/diagram-frame.js"></script>`;
    frame.addEventListener('load', () => {
      if (frame !== active) return;
      frame.contentWindow.postMessage({
        sources: blocks.map(block => block.textContent),
        dark: theme === '-dark' || (!theme && dark.matches),
      }, '*');
    }, { once: true });
    document.body.append(frame);
  }

  window.addEventListener('message', event => {
    const frame = active;
    if (!frame.contentWindow || event.source !== frame.contentWindow) return;
    const { index, svg, width } = event.data ?? {};
    if (!Number.isInteger(index) || !blocks[index]) return;
    // Messages arrive in source order. Release Mermaid as soon as rendering finishes.
    if (index === blocks.length - 1) frame.remove();
    const pre = blocks[index].parentElement;
    const previous = pre.previousElementSibling;
    if (previous?.classList.contains('diagram')) previous.remove();
    pre.hidden = false;
    const showError = () => {
      if (frame !== active) return;
      const error = document.createElement('p');
      error.className = 'diagram';
      error.textContent = 'Could not render Mermaid diagram. Check the source below.';
      pre.before(error);
    };
    if (typeof svg !== 'string' || !svg) return showError();

    // Keep generated SVG out of the preview DOM, including any links and scripts.
    const image = new Image();
    image.alt = 'Mermaid diagram ' + (index + 1);
    image.className = 'diagram';
    if (Number.isFinite(width) && width > 0) image.style.maxWidth = `min(100%, ${width}px)`;
    image.onload = () => {
      if (frame !== active) return;
      pre.before(image);
      pre.hidden = true;
    };
    image.onerror = showError;
    image.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg);
  });

  if (!theme) dark.addEventListener('change', render);
  render();
})();
