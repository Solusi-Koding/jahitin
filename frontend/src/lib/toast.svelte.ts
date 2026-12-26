export const toast = $state({ message: '', bad: false });
let timer: ReturnType<typeof setTimeout>;

export function notify(message: string, bad = false) {
  toast.message = message;
  toast.bad = bad;
  clearTimeout(timer);
  timer = setTimeout(() => (toast.message = ''), bad ? 6000 : 3000);
}

export const notifyError = (err: unknown) => notify(err instanceof Error ? err.message : 'Terjadi kesalahan.', true);
