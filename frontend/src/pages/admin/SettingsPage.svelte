<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Branch, type Company, type Role } from '../../lib/api';
  import { loadCompany, loadWorkspace, session } from '../../lib/session.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';

  interface Person { id: number; name: string; email: string; role: Role; branch_id: number | null; branch_name: string; is_active: boolean }
  const roles: Record<Role, string> = { owner: 'Pemilik', branch_admin: 'Admin cabang', staff: 'Staf' };
  const fields: { key: keyof Company; label: string; max: number; type?: 'text' | 'tel' | 'email' | 'textarea'; rows?: number }[] = [
    { key: 'business_name', label: 'Nama usaha', max: 120 },
    { key: 'tagline', label: 'Kalimat singkat', max: 160 },
    { key: 'description', label: 'Tentang usaha', max: 1000, type: 'textarea', rows: 3 },
    { key: 'address', label: 'Alamat', max: 250, type: 'textarea', rows: 2 },
    { key: 'city', label: 'Kota', max: 100 },
    { key: 'phone', label: 'Telepon', max: 30, type: 'tel' },
    { key: 'whatsapp', label: 'Nomor WhatsApp', max: 30, type: 'tel' },
    { key: 'email', label: 'Email', max: 150, type: 'email' },
    { key: 'bank_name', label: 'Nama bank', max: 60 },
    { key: 'bank_account_number', label: 'Nomor rekening', max: 40 },
    { key: 'bank_account_holder', label: 'Atas nama', max: 120 },
    { key: 'receipt_footer', label: 'Catatan di bawah nota', max: 250, type: 'textarea', rows: 2 },
  ];

  let company = $state<Company | null>(session.company ? { ...session.company } : null);
  let companyError = $state('');
  let people = $state<Person[]>([]);
  let peopleLoading = $state(true);
  let peopleError = $state('');
  let person = $state<(Omit<Person, 'branch_name'> & { password: string }) | null>(null);
  let branch = $state<Branch | null>(null);
  let busy = $state(false);

  async function fetchCompany() {
    companyError = '';
    try {
      await loadCompany();
      if (session.company) company = { ...session.company };
    } catch (err) {
      companyError = err instanceof Error ? err.message : 'Gagal memuat profil usaha.';
    }
  }

  async function loadPeople() {
    peopleLoading = true;
    peopleError = '';
    try {
      people = (await api.get<{ users: Person[] }>('/api/admin/users')).users;
    } catch (err) {
      peopleError = err instanceof Error ? err.message : 'Gagal memuat daftar akun staf.';
    } finally {
      peopleLoading = false;
    }
  }

  $effect(() => {
    if (!company && session.company) company = { ...session.company };
  });

  onMount(() => {
    if (!session.company) fetchCompany();
    loadPeople();
  });

  async function run(action: () => Promise<unknown>) {
    busy = true;
    try {
      await action();
      await Promise.all([loadPeople(), loadWorkspace(), fetchCompany()]);
      person = null;
      branch = null;
      notify('Tersimpan.');
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<section class="grid gap-6">
  <h1 class="page-title">Pengaturan</h1>

  <Load loading={!company && !companyError} error={companyError} retry={fetchCompany}>
    {#if company}
      <form class="card grid gap-4 p-5" onsubmit={(e) => { e.preventDefault(); run(() => api.put('/api/admin/settings', company)); }}>
        <h2 class="font-sans text-lg font-semibold">Profil usaha</h2>
        <div class="grid gap-4 sm:grid-cols-2">
          {#each fields as f (f.key)}
            <label class={['field', { 'sm:col-span-2': f.type === 'textarea' }]}>{f.label}
              {#if f.type === 'textarea'}
                <textarea class="input" rows={f.rows ?? 2} maxlength={f.max} bind:value={company[f.key]}></textarea>
              {:else}
                <input class="input" type={f.type ?? 'text'} maxlength={f.max} required={f.key === 'business_name'} bind:value={company[f.key]} />
              {/if}
            </label>
          {/each}
        </div>
        <button class="btn btn-primary justify-self-start" disabled={busy}>Simpan profil</button>
      </form>
    {/if}
  </Load>

  <section class="card overflow-hidden" aria-labelledby="cabang">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-line px-5 py-4">
      <h2 id="cabang" class="font-sans text-lg font-semibold">Cabang</h2>
      <button class="btn" onclick={() => (branch = { id: 0, code: '', name: '', address: '', city: '', phone: '', is_main: false, is_active: true })}>Tambah cabang</button>
    </div>
    <ul class="divide-y divide-line">
      {#each session.branches as b (b.id)}
        <li class="flex items-center justify-between gap-3 px-5 py-2.5">
          <span class="min-w-0"><strong>{b.name}</strong><span class="block text-sm text-muted">{b.code}{b.city ? `, ${b.city}` : ''}{b.is_active ? '' : ', nonaktif'}</span></span>
          <button class="link min-w-11 justify-center px-2" onclick={() => (branch = { ...b })}>Ubah</button>
        </li>
      {/each}
    </ul>
  </section>

  <section class="card overflow-hidden" aria-labelledby="akun-staf">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-line px-5 py-4">
      <div>
        <h2 id="akun-staf" class="font-sans text-lg font-semibold">Akun staf</h2>
        <p class="text-sm text-muted">Akun untuk masuk ke panel admin. Penjahit dan pekerja borongan dikelola di halaman Upah &amp; kasbon.</p>
      </div>
      <button class="btn" onclick={() => (person = { id: 0, name: '', email: '', role: 'staff', branch_id: session.branches.find((b) => b.is_active)?.id ?? null, is_active: true, password: '' })}>Tambah akun staf</button>
    </div>
    <Load loading={peopleLoading && !people.length} error={peopleError} empty={!people.length} emptyText="Belum ada akun staf." retry={loadPeople}>
      <ul class="divide-y divide-line">
        {#each people as p (p.id)}
          <li class="flex items-center justify-between gap-3 px-5 py-2.5">
            <span class="min-w-0"><strong>{p.name}</strong><span class="block text-sm text-muted">{roles[p.role]}, {p.branch_name}{p.is_active ? '' : ', nonaktif'}</span></span>
            <button class="link min-w-11 justify-center px-2" onclick={() => (person = { ...p, password: '' })}>Ubah</button>
          </li>
        {/each}
      </ul>
    </Load>
  </section>

  <section class="card grid gap-3 p-5" aria-labelledby="cadangan">
    <h2 id="cadangan" class="font-sans text-lg font-semibold">Cadangan data</h2>
    <p class="max-w-prose text-sm text-muted">Unduhan ini berisi seluruh database SQLite usaha (termasuk akun dan kata sandi terenkripsi). File gambar desain di <code class="rounded bg-kraft px-1.5 py-0.5 text-xs text-ink">storage/uploads/designs</code> tidak ikut di dalam file SQLite, jadi cadangkan folder tersebut secara terpisah. Simpan di tempat yang hanya bisa Anda buka.</p>
    <a class="btn justify-self-start" href="/api/admin/backup" download>Unduh cadangan SQLite</a>
  </section>
</section>

{#if branch}
  <Modal title={branch.id ? 'Ubah cabang' : 'Tambah cabang'} onClose={() => (branch = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); const b = branch!; run(() => (b.id ? api.put(`/api/admin/branches/${b.id}`, b) : api.post('/api/admin/branches', b))); }}>
      <label class="field">Nama<input class="input" required maxlength="100" bind:value={branch.name} /></label>
      <label class="field">Kode singkat, tampil di nomor nota<input class="input uppercase" required maxlength="6" bind:value={branch.code} /></label>
      <label class="field">Alamat<textarea class="input" rows="2" maxlength="250" bind:value={branch.address}></textarea></label>
      <label class="field">Kota<input class="input" maxlength="100" bind:value={branch.city} /></label>
      <label class="field">Telepon<input class="input" type="tel" maxlength="30" bind:value={branch.phone} /></label>
      {#if branch.id && !branch.is_main}<label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={branch.is_active} /> Aktif</label>{/if}
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}

{#if person}
  <Modal title={person.id ? 'Ubah akun staf' : 'Tambah akun staf'} onClose={() => (person = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); const p = person!; run(() => (p.id ? api.put(`/api/admin/users/${p.id}`, p) : api.post('/api/admin/users', p))); }}>
      <label class="field">Nama<input class="input" required maxlength="120" bind:value={person.name} /></label>
      <label class="field">Email untuk masuk<input class="input" type="email" autocomplete="off" required maxlength="150" bind:value={person.email} /></label>
      <label class="field">{person.id ? 'Kata sandi baru (kosongkan jika tidak diganti)' : 'Kata sandi'}<input class="input" type="password" autocomplete="new-password" minlength="8" maxlength="72" required={!person.id} bind:value={person.password} /></label>
      <label class="field">Peran<select class="input" bind:value={person.role}>{#each Object.entries(roles) as [key, label] (key)}<option value={key}>{label}</option>{/each}</select></label>
      {#if person.role !== 'owner'}<label class="field">Cabang<select class="input" required bind:value={person.branch_id}>{#each session.branches.filter((b) => b.is_active) as b (b.id)}<option value={b.id}>{b.name}</option>{/each}</select></label>{/if}
      {#if person.id}<label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={person.is_active} /> Aktif</label>{/if}
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}
