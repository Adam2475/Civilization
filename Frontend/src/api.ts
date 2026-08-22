export type User = { id: number; name: string };

export async function getUsers(): Promise<User[]> {
  const res = await fetch('/api/users');
  if (!res.ok) throw new Error(`API ${res.status}`);
  return res.json();
}