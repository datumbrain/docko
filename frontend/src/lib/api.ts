import * as App from '../../wailsjs/go/main/App'
import { BrowserOpenURL, ClipboardSetText } from '../../wailsjs/runtime/runtime'
import type { docker } from '../../wailsjs/go/models'

export type Container = docker.Container
export type Image = docker.Image
export type Volume = docker.Volume
export type Status = docker.Status
export type Disk = docker.Disk
export type Stat = { cpu: string; mem: string }
export type Reclaimable = docker.Reclaimable
export type RunSpec = docker.RunSpec

export const api = App
export const openURL = (url: string) => BrowserOpenURL(url)
export const copyText = (text: string) => ClipboardSetText(text)

// Wails rejects with the Go error's string; normalise to text for the toast.
export function errText(e: unknown): string {
  if (typeof e === 'string') return e
  if (e instanceof Error) return e.message
  return String(e)
}

export type Group = { name: string; items: Container[]; running: number }

// group puts compose stacks first, by name, then standalone containers.
// Anything that crashed floats up: its group first, and itself within it.
export function group(list: Container[]): Group[] {
  const map = new Map<string, Container[]>()
  for (const c of list) {
    const k = c.project || ''
    if (!map.has(k)) map.set(k, [])
    map.get(k)!.push(c)
  }
  const keys = [...map.keys()].sort((a, b) => (a === '' ? 1 : b === '' ? -1 : a.localeCompare(b)))
  const groups = keys.map((k) => {
    const items = map.get(k)!.sort((a, b) => +failed(b) - +failed(a))
    return { name: k, items, running: items.filter((c) => c.state === 'running').length }
  })
  return groups.sort((a, b) => +b.items.some(failed) - +a.items.some(failed))
}

// failed: crash-looping, dead, or exited with an error. 130, 137 and 143 are
// what a plain `docker stop` or Ctrl+C leaves behind, so they do not count.
export function failed(c: Container): boolean {
  if (c.state === 'restarting' || c.state === 'dead') return true
  const m = c.status.match(/^Exited \((\d+)\)/)
  return !!m && !['0', '130', '137', '143'].includes(m[1])
}

const UNITS: Record<string, number> = { B: 1, KiB: 1024, MiB: 1024 ** 2, GiB: 1024 ** 3, TiB: 1024 ** 4 }

// usage adds up docker's "1.5%" and "12.3MiB" strings. CPU is per core, as in
// `docker stats`, so it can pass 100%.
export function usage(list: Stat[]): { cpu: string; mem: string } {
  let cpu = 0
  let mem = 0
  for (const s of list) {
    cpu += parseFloat(s.cpu) || 0
    const m = s.mem.match(/^([\d.]+)\s*([KMGT]?i?B)$/)
    if (m) mem += parseFloat(m[1]) * (UNITS[m[2]] ?? 0)
  }
  const gib = mem / UNITS.GiB
  return { cpu: `${cpu.toFixed(1)}%`, mem: gib >= 1 ? `${gib.toFixed(1)} GiB` : `${Math.round(mem / UNITS.MiB)} MiB` }
}

// shortStatus trims docker's "Exited (0) 3 hours ago" to "Exited 3 hours ago".
export function shortStatus(s: string): string {
  return s.replace(/^Exited \(0\)/, 'Exited').replace(/ \((healthy|unhealthy|health: starting)\)/, '')
}

export function health(s: string): string {
  const m = s.match(/\((healthy|unhealthy|health: starting)\)/)
  return m ? m[1].replace('health: ', '') : ''
}
