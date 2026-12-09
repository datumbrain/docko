import * as App from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import type { docker } from '../../wailsjs/go/models'

export type Container = docker.Container
export type Image = docker.Image
export type Volume = docker.Volume
export type Status = docker.Status
export type Stat = { cpu: string; mem: string }
export type RunSpec = docker.RunSpec

export const api = App
export const openURL = (url: string) => BrowserOpenURL(url)

// Wails rejects with the Go error's string; normalise to text for the toast.
export function errText(e: unknown): string {
  if (typeof e === 'string') return e
  if (e instanceof Error) return e.message
  return String(e)
}

export type Group = { name: string; items: Container[]; running: number }

// group puts compose stacks first, by name, then standalone containers.
export function group(list: Container[]): Group[] {
  const map = new Map<string, Container[]>()
  for (const c of list) {
    const k = c.project || ''
    if (!map.has(k)) map.set(k, [])
    map.get(k)!.push(c)
  }
  const keys = [...map.keys()].sort((a, b) => (a === '' ? 1 : b === '' ? -1 : a.localeCompare(b)))
  return keys.map((k) => {
    const items = map.get(k)!
    return { name: k, items, running: items.filter((c) => c.state === 'running').length }
  })
}

// shortStatus trims docker's "Exited (0) 3 hours ago" to "Exited 3 hours ago".
export function shortStatus(s: string): string {
  return s.replace(/^Exited \(0\)/, 'Exited').replace(/ \((healthy|unhealthy|health: starting)\)/, '')
}

export function health(s: string): string {
  const m = s.match(/\((healthy|unhealthy|health: starting)\)/)
  return m ? m[1].replace('health: ', '') : ''
}
