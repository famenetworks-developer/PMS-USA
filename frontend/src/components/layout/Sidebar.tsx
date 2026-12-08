import React from 'react';
import { NavLink } from 'react-router-dom';
import {
  LayoutDashboard,
  CalendarCheck,
  Calendar,
  ConciergeBell,
  BedDouble,
  Sparkles,
  Users,
  UtensilsCrossed,
  Receipt,
  Boxes,
  Truck,
  Wrench,
  UserCheck,
  TrendingUp,
  FileBarChart2,
  Settings,
  LogOut,
  Building2,
  X,
} from 'lucide-react';
import { clsx } from 'clsx';
import { useAuth } from '../../contexts/AuthContext';

const NAV_GROUPS = [
  {
    title: 'Operations',
    items: [
      { name: 'Dashboard', path: '/', icon: LayoutDashboard },
      { name: 'Front Desk', path: '/frontdesk', icon: ConciergeBell },
      { name: 'Booking Calendar', path: '/calendar', icon: Calendar },
      { name: 'Reservations', path: '/reservations', icon: CalendarCheck },
      { name: 'Rooms & Floors', path: '/rooms', icon: BedDouble },
      { name: 'Housekeeping', path: '/housekeeping', icon: Sparkles },
    ],
  },
  {
    title: 'Hospitality',
    items: [
      { name: 'Guests & CRM', path: '/guests', icon: Users },
      { name: 'Restaurant & POS', path: '/restaurant', icon: UtensilsCrossed },
      { name: 'Billing & Folios', path: '/finance', icon: Receipt },
    ],
  },
  {
    title: 'Logistics & Assets',
    items: [
      { name: 'Inventory', path: '/inventory', icon: Boxes },
      { name: 'Procurement', path: '/procurement', icon: Truck },
      { name: 'Maintenance', path: '/maintenance', icon: Wrench },
    ],
  },
  {
    title: 'Enterprise',
    items: [
      { name: 'Employees & HR', path: '/employees', icon: UserCheck },
      { name: 'Revenue & Rates', path: '/revenue', icon: TrendingUp },
      { name: 'Reports & Analytics', path: '/reports', icon: FileBarChart2 },
      { name: 'Settings & Audit', path: '/settings', icon: Settings },
    ],
  },
];

interface SidebarProps {
  open: boolean;
  onClose: () => void;
}

export const Sidebar: React.FC<SidebarProps> = ({ open, onClose }) => {
  const { user, logout } = useAuth();

  return (
    <aside className={`glass-sidebar fixed bottom-2.5 left-2.5 top-2.5 z-40 flex w-[min(268px,calc(100vw-1.25rem))] flex-col overflow-hidden rounded-[28px] border border-white/30 text-white transition-transform duration-300 ease-out ${open ? 'translate-x-0' : '-translate-x-[calc(100%+1rem)] lg:translate-x-0'}`}>
      {/* Brand Header */}
      <div className="relative z-10 flex h-[74px] shrink-0 items-center gap-3 border-b border-white/[0.12] px-4">
        <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-white/15 bg-gradient-to-br from-[#d7a13a] to-[#b97818] shadow-[0_8px_22px_rgba(5,20,20,.25),inset_0_1px_0_rgba(255,255,255,.32)]">
          <Building2 className="h-5 w-5 text-[#14110f]" />
        </div>
        <div className="flex flex-col">
          <span className="font-serif text-[19px] font-bold leading-5 tracking-tight text-[#fffdf7]">
            Hotel<span className="text-hotel-accent">OS</span>
          </span>
          <span className="mt-1 text-[9px] font-semibold uppercase tracking-[.17em] text-white/55">
            Property PMS
          </span>
        </div>
        <button onClick={onClose} className="ml-auto rounded-lg p-2 text-white/65 hover:bg-white/10 lg:hidden" aria-label="Close menu"><X className="h-5 w-5" /></button>
      </div>

      {/* Active Property Selector */}
      <div className="relative z-10 mx-3 mt-3.5 flex min-h-[56px] items-center rounded-2xl border border-white/25 bg-white/[0.075] px-3.5 py-2.5 text-xs shadow-[inset_0_1px_0_rgba(255,255,255,.1),0_8px_22px_rgba(3,19,21,.1)]">
        <div className="flex flex-col min-w-0">
          <span className="text-[9px] font-bold uppercase tracking-[.14em] text-[#e5b957]">
            Current Property
          </span>
          <span className="mt-0.5 truncate text-[12px] font-semibold text-white">
            Grand Residence Dhaka
          </span>
        </div>
      </div>

      {/* Nav Navigation */}
      <nav aria-label="Main navigation" className="sidebar-nav relative z-10 min-h-0 flex-1 space-y-4 overflow-y-auto px-3 py-3.5">
        {NAV_GROUPS.map((group) => (
          <div key={group.title} className="space-y-1">
            <span className="sidebar-group-title block px-3 text-[9px] font-bold uppercase tracking-[.17em] text-white/46">
              {group.title}
            </span>
            <div className="mt-1.5 space-y-0.5">
              {group.items.map((item) => (
                <NavLink
                  key={item.path}
                  to={item.path}
                  end={item.path === '/'}
                  onClick={onClose}
                  className={({ isActive }) =>
                    clsx(
                      'group relative flex items-center rounded-xl border border-transparent text-xs font-medium transition-all duration-200',
                      'min-h-11 gap-2.5 px-2.5 lg:min-h-9',
                      isActive
                        ? 'border-white/70 bg-[#f4f7f4]/95 text-[#123b35] font-semibold shadow-[0_9px_22px_rgba(0,0,0,.17),inset_0_1px_0_rgba(255,255,255,.9)]'
                        : 'text-white/72 hover:bg-white/[0.11] hover:text-white'
                    )
                  }
                >
                  {({ isActive }) => (
                    <>
                      <span className={clsx('flex h-7 w-7 shrink-0 items-center justify-center rounded-lg transition-colors', isActive ? 'bg-[#dfe9e4] shadow-[inset_0_1px_0_rgba(255,255,255,.8)]' : 'bg-transparent group-hover:bg-white/[0.08]')}>
                        <item.icon className={clsx(
                          'h-[15px] w-[15px] transition-colors',
                          isActive ? 'text-[#124c40]' : 'text-white/55 group-hover:text-white'
                        )} />
                      </span>
                      <span className="truncate">{item.name}</span>
                    </>
                  )}
                </NavLink>
              ))}
            </div>
          </div>
        ))}
      </nav>

      {/* Account controls stay visible below the scrolling navigation. */}
      <div className="relative z-10 shrink-0 border-t border-white/[0.12] p-2.5">
        <div className="flex min-h-[58px] items-center rounded-2xl border border-white/20 bg-white/[0.085] p-2.5 shadow-[inset_0_1px_0_rgba(255,255,255,.1)]">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-white/15 bg-gradient-to-br from-[#dfae4d] to-[#b9791d] font-bold text-xs text-[#17130e] shadow-[0_6px_16px_rgba(0,0,0,.18)]">
              {user?.first_name?.[0] || 'A'}
            </div>
            <div className="flex flex-col min-w-0">
              <span className="truncate text-xs font-semibold text-white">
                {user ? `${user.first_name} ${user.last_name}` : 'Admin'}
              </span>
              <span className="truncate text-[11px] capitalize text-white/55">
                {user?.role?.replace(/_/g, ' ') || 'Super Admin'}
              </span>
            </div>
          </div>
        </div>
        <button
          type="button"
          onClick={logout}
          aria-label="Log out"
          className="mt-2 flex h-10 w-full items-center gap-3 rounded-xl border border-white/15 px-3 text-sm font-semibold text-white/85 transition-colors hover:border-rose-300/30 hover:bg-rose-400/15 hover:text-white focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#e7bd66]"
        >
          <LogOut className="h-4 w-4 shrink-0" />
          <span>Log out</span>
        </button>
      </div>
    </aside>
  );
};

