export class ApiError extends Error {
  constructor(public status: number, message: string, public fields: Record<string, string[]> = {}) {
    super(message);
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, {
      method,
      credentials: 'same-origin',
      headers: { Accept: 'application/json', ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}) },
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new ApiError(0, 'Tidak ada koneksi. Periksa internet lalu coba lagi.');
  }
  if (res.status === 204) return undefined as T;

  let data: any = {};
  try {
    data = await res.json();
  } catch {
    data = {};
  }
  if (!res.ok) {
    const fields: Record<string, string[]> = {};
    if (Array.isArray(data?.errors)) {
      for (const item of data.errors) {
        if (item?.field) fields[item.field] = item.messages || [item.message || 'Tidak valid'];
      }
    } else if (data?.errors && typeof data.errors === 'object') {
      Object.assign(fields, data.errors);
    }
    const message = Object.values(fields).flat()[0] || data?.message || `Terjadi kesalahan (${res.status})`;
    throw new ApiError(res.status, message, fields);
  }
  return data as T;
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body: unknown = {}) => request<T>('POST', path, body),
  put: <T>(path: string, body: unknown) => request<T>('PUT', path, body),
  del: <T>(path: string) => request<T>('DELETE', path),
};

export function query(params: Record<string, string | number | undefined | null>): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') search.set(key, String(value));
  }
  return `?${search}`;
}

export type Role = 'owner' | 'branch_admin' | 'staff';
export interface User { id: number; name: string; email: string; role: Role; branch_id: number | null }
export interface Branch { id: number; code: string; name: string; address: string; city: string; phone: string; is_main: boolean; is_active: boolean }
export interface Company {
  business_name: string; tagline: string; description: string; address: string; city: string; phone: string;
  whatsapp: string; email: string; bank_name: string; bank_account_number: string; bank_account_holder: string; receipt_footer: string;
}
export type AccountType = 'asset' | 'liability' | 'equity' | 'revenue' | 'expense';
export interface Account { id: number; code: string; name: string; type: AccountType; system_key: string | null; is_cash: boolean; quick_entry: boolean; is_active: boolean }
export interface PageMeta { page: number; per_page: number; total: number; last_page: number }
