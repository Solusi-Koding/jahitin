import {
  Award, Baby, BadgeCheck, BookOpen, CakeSlice, CalendarDays, Camera, Car, Clock, Coffee, CreditCard, Droplets, Dumbbell, Flame, Flower2, Gift,
  Globe, Hammer, Heart, House, Key, Laptop, Leaf, Link, Mail, MapPin, MessageCircle, Moon, Music, Package, Paintbrush, Palette, PawPrint, Percent,
  Phone, Recycle, Ruler, Scissors, ShieldCheck, Shirt, ShoppingBag, ShoppingCart, Smartphone, Smile, Sparkles, Star, Store, Sun, ThumbsUp, Truck,
  Users, Utensils, Video, Wallet, Wind, Wrench, Zap,
} from '@lucide/svelte';
import type { Component } from 'svelte';

export const icons: Record<string, Component<any>> = {
  'badge-check': BadgeCheck, 'shield-check': ShieldCheck, star: Star, heart: Heart, sparkles: Sparkles, 'thumbs-up': ThumbsUp, award: Award, smile: Smile,
  clock: Clock, calendar: CalendarDays, truck: Truck, package: Package, 'map-pin': MapPin, store: Store, house: House, car: Car,
  'message-circle': MessageCircle, phone: Phone, mail: Mail, globe: Globe, link: Link, camera: Camera, video: Video, music: Music,
  'shopping-bag': ShoppingBag, 'shopping-cart': ShoppingCart, wallet: Wallet, 'credit-card': CreditCard, percent: Percent, gift: Gift, zap: Zap, flame: Flame,
  utensils: Utensils, coffee: Coffee, cake: CakeSlice, leaf: Leaf, flower: Flower2, droplets: Droplets, sun: Sun, moon: Moon, wind: Wind, recycle: Recycle,
  scissors: Scissors, shirt: Shirt, ruler: Ruler, palette: Palette, paintbrush: Paintbrush, wrench: Wrench, hammer: Hammer, key: Key,
  smartphone: Smartphone, laptop: Laptop, 'book-open': BookOpen, baby: Baby, paw: PawPrint, dumbbell: Dumbbell, users: Users,
};
