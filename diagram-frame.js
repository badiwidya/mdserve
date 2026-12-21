window.addEventListener('message', async event => {
  if (event.source !== parent) return;
  const { sources, dark } = event.data;
  window.mermaid?.initialize({
    startOnLoad: false,
    securityLevel: 'strict',
    theme: dark ? 'dark' : 'default',
  });
  for (const [index, source] of sources.entries()) {
    try {
      const { svg } = await mermaid.render('diagram-' + index, source);
      // Mermaid's percentage width loses its inline max-width when loaded as an image.
      const root = new DOMParser().parseFromString(svg, 'image/svg+xml').documentElement;
      const width = root.viewBox.baseVal.width;
      parent.postMessage({ index, svg, width }, '*');
    } catch {
      parent.postMessage({ index }, '*');
    }
  }
}, { once: true });
