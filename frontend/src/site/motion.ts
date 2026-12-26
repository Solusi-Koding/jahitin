/** Shared entrance motion for the landing page. Slow for photos and headings, never for controls. */
const SETTLE = 'cubic-bezier(0.16, 1, 0.3, 1)';
const RISE = 'cubic-bezier(0.22, 0.61, 0.36, 1)';
const TARGETS = 'h1, h2, .site-lead, .site-card, .site-pic, li, [data-rise], [data-first] h1 ~ *';
const STILL = 'form, dialog, nav, [data-still], .site-marquee';

function entrance(el: HTMLElement) {
  const photo = el.classList.contains('site-pic') ? el.querySelector<HTMLElement>(':scope > img') : null;
  if (photo) return photo.animate([{ opacity: 0, scale: 1.16 }, { opacity: 1, offset: 0.4 }, { opacity: 1, scale: 1 }], { duration: 1700, easing: SETTLE, fill: 'backwards' });
  if (el.matches('h1, h2')) {
    // Never clipped completely: the observer treats a fully clipped element as out of view.
    return el.animate(
      [{ opacity: 0, translate: '0 0.55em', clipPath: 'inset(0 -0.2em 85% -0.2em)' }, { opacity: 1, offset: 0.35 }, { opacity: 1, translate: '0 0', clipPath: 'inset(-0.2em)' }],
      { duration: 1100, easing: SETTLE, fill: 'backwards' },
    );
  }
  return el.animate([{ opacity: 0, translate: '0 26px' }, { opacity: 1, translate: '0 0' }], { duration: 850, easing: RISE, fill: 'backwards' });
}

/** Attach to the page root. Nothing is hidden by CSS, so the page stays readable if this never runs. */
export function moving(root: HTMLElement) {
  if (matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) return;
  const waiting = new Map<Element, Animation>();
  const touched = new WeakSet<Element>();

  function release(el: Element) {
    waiting.get(el)?.cancel();
    waiting.delete(el);
    seen.unobserve(el);
  }
  const seen = new IntersectionObserver((entries) => {
    const batch = entries.filter((e) => e.isIntersecting && waiting.has(e.target));
    // Already scrolled past, for example after a reload halfway down the page.
    for (const e of entries) if (!e.isIntersecting && e.boundingClientRect.bottom < 0) release(e.target);
    batch.sort((a, b) => (Math.abs(a.boundingClientRect.top - b.boundingClientRect.top) > 8 ? a.boundingClientRect.top - b.boundingClientRect.top : a.boundingClientRect.left - b.boundingClientRect.left));
    batch.forEach(({ target }, i) => {
      const motion = waiting.get(target)!;
      waiting.delete(target);
      seen.unobserve(target);
      motion.effect?.updateTiming({ delay: Math.min(i * 80, 480) });
      const photo = target.querySelector<HTMLImageElement>(':scope > img');
      if (!target.classList.contains('site-pic') || !photo || photo.complete) return motion.play();
      const play = () => motion.play();
      photo.addEventListener('load', play, { once: true });
      photo.addEventListener('error', play, { once: true });
    });
  }, { rootMargin: '0px 0px -8% 0px' });

  function add(scope: Element) {
    const found = [...scope.querySelectorAll<HTMLElement>(TARGETS)];
    if (scope instanceof HTMLElement && scope.matches(TARGETS)) found.unshift(scope);
    for (const el of found) {
      const section = el.closest('main > section');
      if (!section || touched.has(section) || waiting.has(el) || el.closest(STILL)) continue;
      const outer = el.parentElement?.closest(TARGETS);
      if (outer && section.contains(outer) && !el.classList.contains('site-pic')) continue;
      const motion = entrance(el);
      motion.pause();
      waiting.set(el, motion);
      seen.observe(el);
    }
  }
  add(root);

  // Lists filled from the API move in too, but not once the visitor uses the section: a filter must answer at once.
  const late = new MutationObserver((changes) => {
    for (const c of changes) for (const node of c.addedNodes) if (node instanceof Element && node.isConnected) add(node);
    for (const el of waiting.keys()) if (!el.isConnected) release(el);
  });
  late.observe(root, { childList: true, subtree: true });

  function use(e: Event) {
    const section = (e.target as Element).closest?.('main > section');
    if (!section) return;
    touched.add(section);
    for (const el of waiting.keys()) if (section.contains(el) && (e.type !== 'focusin' || el.contains(e.target as Node))) release(el);
  }
  const showAll = () => { for (const el of [...waiting.keys()]) release(el); };

  const header = root.querySelector<HTMLElement>(':scope > header');
  let last = scrollY;
  function hideHeader() {
    const step = scrollY - last;
    if (!header || Math.abs(step) < 6) return;
    last = scrollY;
    const busy = header.querySelector('[aria-expanded="true"], :focus-visible');
    header.toggleAttribute('data-away', !busy && step > 0 && scrollY > 160);
  }

  root.addEventListener('pointerdown', use);
  root.addEventListener('focusin', use);
  addEventListener('scroll', hideHeader, { passive: true });
  addEventListener('beforeprint', showAll);
  return () => {
    root.removeEventListener('pointerdown', use);
    root.removeEventListener('focusin', use);
    removeEventListener('scroll', hideHeader);
    removeEventListener('beforeprint', showAll);
    late.disconnect();
    seen.disconnect();
    showAll();
    header?.removeAttribute('data-away');
  };
}
