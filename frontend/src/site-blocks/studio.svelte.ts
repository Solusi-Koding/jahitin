import { api } from '../lib/api';
import { gridToSizes, gridTotal, requestKey, type Product, type Quote } from '../lib/shop.svelte';
import { site } from '../site/state.svelte';

export const categories: Record<string, string> = { kaos: 'Kaos', kemeja: 'Kemeja', jaket: 'Jaket', celana: 'Celana', custom: 'Custom' };
export const fromPrice = (p: Product) => (p.tiers.length ? Math.min(...p.tiers.map((t) => t.price)) : p.base_price);
export const photoKey = (category: string) => `photo_${category in categories ? category : 'custom'}`;

/** The picture of a product type, which the owner may change in the catalog section. */
export function photoOf(category: string, props = site.doc?.blocks.find((b) => b.type === 'jahitin.katalog')?.props): string {
  const key = photoKey(category);
  return props?.[key] || `/photos/${key.slice(6)}.webp`;
}

/** Catalog, size sheet, and quote shared by the landing page sections and the quote form. */
class Studio {
  products = $state<Product[]>([]);
  loading = $state(true);
  error = $state('');
  productId = $state(0);
  grid = $state<Record<string, number>>({});
  picked = $state<string[]>([]);
  quote = $state<Quote | null>(null);
  pricing = $state(false);
  priceError = $state('');
  asking = $state(false);
  sent = $state(false);
  key = requestKey();

  product = $derived(this.products.find((p) => p.id === this.productId) ?? this.products[0]);
  sizes = $derived(this.product ? gridToSizes(this.grid, this.product.has_sleeve) : []);
  total = $derived(this.product ? gridTotal(this.grid, this.product.has_sleeve) : 0);
  options = $derived(this.picked.filter((name) => this.product?.options.some((o) => o.name === name)));
  days = $derived(this.product ? this.product.design_days + this.product.steps.reduce((sum, s) => sum + s.days, 0) : 0);
  perPiece = $derived(this.quote?.qty ? this.quote.average : (this.quote?.unit_base ?? this.product?.base_price ?? 0) + (this.quote?.option_price ?? 0));
  savings = $derived(this.product && this.quote?.qty ? Math.max(0, this.product.base_price - this.quote.unit_base) : 0);
  lowest = $derived(this.products.length ? Math.min(...this.products.map(fromPrice)) : null);
  progress = $derived.by(() => {
    const q = this.quote;
    if (!q || !q.need || !q.next_min) return this.total > 0 ? 100 : 0;
    const from = q.tier_min <= 1 ? 0 : q.tier_min;
    return Math.max(8, Math.min(100, Math.round(((this.total - from) / Math.max(q.next_min - from, 1)) * 100)));
  });

  #started = false;

  start() {
    if (this.#started) return;
    this.#started = true;
    this.load();
  }

  async load() {
    this.loading = true;
    this.error = '';
    try {
      this.products = (await api.get<{ products: Product[] }>('/api/public/catalog')).products ?? [];
    } catch (err) {
      this.error = err instanceof Error ? err.message : 'Katalog gagal dimuat.';
    } finally {
      this.loading = false;
    }
  }

  /** Asks the server for the price; returns a function that drops the request. */
  price(): () => void {
    if (!this.product) return () => {};
    const body = { product_id: this.product.id, sizes: this.sizes, options: this.options };
    let current = true;
    this.pricing = true;
    const timer = setTimeout(async () => {
      try {
        const quote = await api.post<Quote>('/api/public/estimate', body);
        if (!current) return;
        this.quote = quote;
        this.priceError = '';
      } catch (err) {
        if (current) this.priceError = err instanceof Error ? err.message : 'Harga gagal dihitung.';
      } finally {
        if (current) this.pricing = false;
      }
    }, 180);
    return () => { current = false; clearTimeout(timer); };
  }

  toggle(option: string) {
    this.picked = this.picked.includes(option) ? this.picked.filter((x) => x !== option) : [...this.picked, option];
  }

  show(id = 0) {
    if (id) this.productId = id;
    document.querySelector('[data-calculator]')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }

  ask() {
    this.sent = false;
    this.asking = true;
  }

  asked() {
    this.sent = true;
    this.key = requestKey();
  }
}

export const studio = new Studio();
