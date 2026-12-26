import { api, type Account, type Branch, type Company, type User } from './api';

export const session = $state({
  user: null as User | null,
  company: null as Company | null,
  demo: false,
  ready: false,
  branches: [] as Branch[],
  accounts: [] as Account[],
  /** Branch the owner is looking at; 0 means all branches. */
  branchId: 0,
});

export const isOwner = () => session.user?.role === 'owner';
export const isManager = () => isOwner() || session.user?.role === 'branch_admin';
export const activeBranches = () => session.branches.filter((b) => b.is_active);
/** Businesses with one branch never see branch controls. */
export const hasBranches = () => activeBranches().length > 1;
export const canPickBranch = () => isOwner() && hasBranches();
export const cashAccounts = () => session.accounts.filter((a) => a.is_cash && a.is_active);

/** Branch to preselect in a new form. */
export function defaultBranch(): number {
  return session.user?.branch_id || session.branchId || activeBranches().find((b) => b.is_main)?.id || activeBranches()[0]?.id || 0;
}

export function setBranch(id: number) {
  session.branchId = id;
  localStorage.setItem('branch', String(id));
}

const fullCompany = async () => (await api.get<{ company: Company }>('/api/admin/settings')).company;

export async function loadCompany() {
  const res = await api.get<{ company: Company; demo: boolean }>('/api/public/profile');
  session.company = session.user ? await fullCompany() : res.company;
  session.demo = res.demo;
}

export async function loadWorkspace() {
  const [branches, accounts] = await Promise.all([
    api.get<{ branches: Branch[] }>('/api/admin/branches'),
    api.get<{ accounts: Account[] }>('/api/admin/accounts'),
  ]);
  session.branches = branches.branches;
  session.accounts = accounts.accounts;
  const saved = Number(localStorage.getItem('branch') || 0);
  session.branchId = isOwner() && activeBranches().some((b) => b.id === saved) ? saved : 0;
}

/** Sets the full company together with the user, or Settings could open on the public copy and save a blank bank account. */
async function enter(user: User) {
  const company = await fullCompany();
  session.company = company;
  session.user = user;
  await loadWorkspace();
}

export async function restore() {
  try {
    await enter((await api.get<{ user: User }>('/api/auth/me')).user);
  } catch {
    session.user = null;
  } finally {
    session.ready = true;
  }
}

export async function login(email: string, password: string) {
  await enter((await api.post<{ user: User }>('/api/auth/login', { email, password, remember: true })).user);
  session.ready = true;
}

export async function logout() {
  await api.post('/api/auth/logout');
  session.user = null;
}
