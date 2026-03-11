import { Link, useMatchRoute } from '@tanstack/react-router'
import { cn } from '@/lib/utils'
import {
  LayoutDashboard,
  Layers,
  Box,
  Container,
  Server,
  HardDrive,
  Network,
  KeyRound,
  BookMarked,
  Settings,
  ShieldCheck,
  ScrollText,
  Bell,
  Scale,
} from 'lucide-react'

interface NavItem {
  label: string
  to: string
  icon: React.ReactNode
}

interface NavGroup {
  title: string
  items: NavItem[]
}

const navGroups: NavGroup[] = [
  {
    title: 'Overview',
    items: [
      { label: 'Dashboard', to: '/', icon: <LayoutDashboard size={18} /> },
    ],
  },
  {
    title: 'Applications',
    items: [
      { label: 'Stacks', to: '/stacks', icon: <Layers size={18} /> },
      { label: 'Services', to: '/services', icon: <Box size={18} /> },
      { label: 'Containers', to: '/containers', icon: <Container size={18} /> },
      { label: 'Load Balancers', to: '/load-balancers', icon: <Scale size={18} /> },
    ],
  },
  {
    title: 'Infrastructure',
    items: [
      { label: 'Hosts', to: '/hosts', icon: <Server size={18} /> },
      { label: 'Registries', to: '/registries', icon: <BookMarked size={18} /> },
      { label: 'Catalog', to: '/catalog', icon: <BookMarked size={18} /> },
    ],
  },
  {
    title: 'Storage',
    items: [
      { label: 'Volumes', to: '/volumes', icon: <HardDrive size={18} /> },
      { label: 'Networks', to: '/networks', icon: <Network size={18} /> },
      { label: 'Secrets', to: '/secrets', icon: <KeyRound size={18} /> },
    ],
  },
  {
    title: 'System',
    items: [
      { label: 'Logs', to: '/logs', icon: <ScrollText size={18} /> },
      { label: 'Alerts', to: '/alerts', icon: <Bell size={18} /> },
      { label: 'Settings', to: '/settings', icon: <Settings size={18} /> },
    ],
  },
]

export function Sidebar() {
  const matchRoute = useMatchRoute()

  return (
    <aside className="w-60 h-screen bg-kontrol-surface border-r border-kontrol-border flex flex-col fixed left-0 top-0 z-40">
      <div className="flex items-center gap-2.5 px-5 h-14 border-b border-kontrol-border shrink-0">
        <ShieldCheck size={24} className="text-kontrol-accent" />
        <span className="text-lg font-bold tracking-tight">Kontrol</span>
      </div>

      <nav className="flex-1 overflow-y-auto py-4 px-3 space-y-6">
        {navGroups.map((group) => (
          <div key={group.title}>
            <h3 className="px-3 mb-2 text-[10px] font-semibold uppercase tracking-widest text-kontrol-text-dim">
              {group.title}
            </h3>
            <div className="space-y-0.5">
              {group.items.map((item) => {
                const isActive = item.to === '/'
                  ? matchRoute({ to: '/', fuzzy: false })
                  : matchRoute({ to: item.to, fuzzy: true })

                return (
                  <Link
                    key={item.to}
                    to={item.to}
                    className={cn(
                      'sidebar-link',
                      isActive && 'sidebar-link-active',
                    )}
                  >
                    {item.icon}
                    <span>{item.label}</span>
                  </Link>
                )
              })}
            </div>
          </div>
        ))}
      </nav>

      <div className="px-3 py-3 border-t border-kontrol-border shrink-0">
        <div className="flex items-center gap-2 px-3 py-2 text-xs text-kontrol-text-dim">
          <div className="w-2 h-2 rounded-full bg-emerald-400" />
          <span>v0.1.0</span>
        </div>
      </div>
    </aside>
  )
}
