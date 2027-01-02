import type { AdminProfile } from '../types/api'

const TOKEN_KEY = 'manage_token'
const ADMIN_KEY = 'manage_admin'

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}

export function setAuth(token: string, admin: AdminProfile): void {
  localStorage.setItem(TOKEN_KEY, token)
  localStorage.setItem(ADMIN_KEY, JSON.stringify(admin))
}

export function updateStoredAdmin(admin: AdminProfile): void {
  if (!getToken()) return
  localStorage.setItem(ADMIN_KEY, JSON.stringify(admin))
}

export function getStoredAdmin(): AdminProfile | null {
  const raw = localStorage.getItem(ADMIN_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as AdminProfile
  } catch {
    return null
  }
}

export function clearAuth(): void {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(ADMIN_KEY)
}