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
      parent.postMessage({ index, svg }, '*');
    } catch {
      parent.postMessage({ index }, '*');
    }
  }
}, { once: true });
