(() => {
  const hint = document.querySelector('template#remote-image');
  if (hint) {
    for (const image of document.querySelectorAll('.markdown-body img[src]')) {
      let url;
      try {
        url = new URL(image.src);
      } catch {
        continue;
      }
      if (url.origin === location.origin || !['http:', 'https:'].includes(url.protocol)) continue;
      const placeholder = hint.content.cloneNode(true);
      placeholder.querySelector('strong').textContent = image.alt.trim() || url.hostname;
      image.replaceWith(placeholder);
    }
  }

  const version = document.currentScript.dataset.version;
  const query = new URLSearchParams({ path: decodeURIComponent(location.pathname), version });
  const stream = new EventSource('/_mdserve/events?' + query);
  stream.onmessage = () => {
    stream.close();
    location.reload();
  };

  const blocks = [...document.querySelectorAll('pre > code[class^="language-"]')]
    .filter(block => !block.classList.contains('language-mermaid') && block.textContent.length <= 100000);
  if (!blocks.length) return;
  const script = document.createElement('script');
  script.src = '/_mdserve/assets/highlight.min.js';
  script.onload = () => {
    for (const block of blocks) {
      const language = block.classList[0].slice('language-'.length);
      if (hljs.getLanguage(language)) hljs.highlightElement(block);
    }
  };
  document.head.append(script);
})();
