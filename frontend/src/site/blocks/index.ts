import type { Component } from 'svelte';
import type { Block } from '../types';
import About from './About.svelte';
import Compare from './Compare.svelte';
import Contact from './Contact.svelte';
import Cta from './Cta.svelte';
import Faq from './Faq.svelte';
import Features from './Features.svelte';
import Gallery from './Gallery.svelte';
import Hero from './Hero.svelte';
import Hours from './Hours.svelte';
import Links from './Links.svelte';
import Locations from './Locations.svelte';
import Marquee from './Marquee.svelte';
import Products from './Products.svelte';
import Promo from './Promo.svelte';
import Stats from './Stats.svelte';
import Steps from './Steps.svelte';
import Team from './Team.svelte';
import Testimonials from './Testimonials.svelte';
import Text from './Text.svelte';
import Video from './Video.svelte';

/** Block types are stored in published pages: add new ones freely, never rename or remove one. */
export const coreBlocks: Record<string, Component<{ block: Block }>> = {
  hero: Hero, tentang: About, keunggulan: Features, langkah: Steps, angka: Stats, galeri: Gallery, testimoni: Testimonials, tanya: Faq,
  produk: Products, promo: Promo, ajakan: Cta, lokasi: Locations, jam: Hours, kontak: Contact, video: Video, pita: Marquee,
  banding: Compare, tautan: Links, teks: Text, tim: Team,
};
