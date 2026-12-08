import { apiClient } from './client';
// Each object below groups the requests for one PMS feature. Pages use these
// functions so API paths and response shapes stay in one file.
import {
  DashboardData,
  Room,
  RoomType,
  Floor,
  Reservation,
  Guest,
  GuestFolio,
  Invoice,
  HousekeepingTask,
  RestaurantTable,
  MenuCategory,
  RestaurantOrder,
  InventoryItem,
  Supplier,
  PurchaseOrder,
  MaintenanceRequest,
  Employee,
  Shift,
  Hotel,
  AuditLogItem,
  NotificationItem,
  User,
  UserRole,
} from '../types';

export const authApi = {
  login: async (credentials: { username: string; password: string }) => {
    const response = await apiClient.post('/auth/login', credentials);
    return response.data;
  },
  getMe: async () => {
    const response = await apiClient.get('/auth/me');
    return response.data;
  },
};

export const dashboardApi = {
  getStats: async (): Promise<DashboardData> => {
    const response = await apiClient.get('/dashboard/stats');
    const data = response.data;
    return {
      ...data,
      revenue_trend: data.revenue_trend ?? [],
      source_breakdown: data.source_breakdown ?? [],
      recent_reservations: data.recent_reservations ?? [],
      upcoming_arrivals: data.upcoming_arrivals ?? [],
      upcoming_departures: data.upcoming_departures ?? [],
      notifications: data.notifications ?? [],
    };
  },
};

export const roomsApi = {
  getRooms: async (params?: { status?: string; floor_id?: string; room_type_id?: string }): Promise<Room[]> => {
    const response = await apiClient.get('/rooms', { params });
    return response.data.rooms ?? [];
  },
  getRoomTypes: async (): Promise<RoomType[]> => {
    const response = await apiClient.get('/room-types');
    return response.data.room_types ?? [];
  },
  getFloors: async (): Promise<Floor[]> => {
    const response = await apiClient.get('/floors');
    return response.data.floors ?? [];
  },
  createRoom: async (data: any): Promise<Room> => {
    const response = await apiClient.post('/rooms', data);
    return response.data.room;
  },
  updateStatus: async (id: string, status: string, notes?: string): Promise<Room> => {
    const response = await apiClient.patch(`/rooms/${id}/status`, { status, notes });
    return response.data.room;
  },
};

export const reservationsApi = {
  getReservations: async (params?: { status?: string; search?: string; from_date?: string; to_date?: string }): Promise<Reservation[]> => {
    const response = await apiClient.get('/reservations', { params });
    return response.data.reservations ?? [];
  },
  getReservationById: async (id: string): Promise<{ reservation: Reservation; folio: GuestFolio | null }> => {
    const response = await apiClient.get(`/reservations/${id}`);
    return response.data;
  },
  createReservation: async (data: any): Promise<{ reservation: Reservation; message: string }> => {
    const response = await apiClient.post('/reservations', data);
    return response.data;
  },
  cancelReservation: async (id: string, reason?: string): Promise<{ reservation: Reservation; message: string }> => {
    const response = await apiClient.post(`/reservations/${id}/cancel`, { reason });
    return response.data;
  },
  getCalendarTimeline: async (): Promise<any[]> => {
    const response = await apiClient.get('/reservations/calendar');
    return response.data.timeline ?? [];
  },
};

export const frontdeskApi = {
  getArrivals: async (): Promise<Reservation[]> => {
    const response = await apiClient.get('/frontdesk/arrivals');
    return response.data.arrivals ?? [];
  },
  getDepartures: async (): Promise<Reservation[]> => {
    const response = await apiClient.get('/frontdesk/departures');
    return response.data.departures ?? [];
  },
  getInHouse: async (): Promise<Reservation[]> => {
    const response = await apiClient.get('/frontdesk/in-house');
    return response.data.in_house ?? [];
  },
  checkIn: async (data: { reservation_id: string; room_id?: string; deposit_amount?: number; payment_method?: string; identity_verified?: boolean; notes?: string; guest_identity?: { first_name: string; last_name: string; id_number: string; date_of_birth?: string; address?: string; nationality?: string } }) => {
    const response = await apiClient.post('/frontdesk/check-in', data);
    return response.data;
  },
  checkOut: async (data: { reservation_id: string; payment_method?: string; settle_payment: boolean; notes?: string }) => {
    const response = await apiClient.post('/frontdesk/check-out', data);
    return response.data;
  },
  transferRoom: async (data: { reservation_id: string; new_room_id: string; reason?: string }) => {
    const response = await apiClient.post('/frontdesk/transfer-room', data);
    return response.data;
  },
};

export interface ParsedNIDIdentity {
  first_name: string;
  last_name: string;
  id_number: string;
  date_of_birth: string;
  address: string;
  nationality: string;
  warnings: string[];
}

export const identityApi = {
  parseNID: async (rawText: string): Promise<ParsedNIDIdentity> => {
    const response = await apiClient.post('/identity/nid/parse', { raw_text: rawText });
    return response.data.identity;
  },
};

export const guestsApi = {
  getGuests: async (params?: { search?: string; vip?: string }): Promise<Guest[]> => {
    const response = await apiClient.get('/guests', { params });
    return response.data.guests ?? [];
  },
  getGuestById: async (id: string): Promise<{ guest: Guest; reservations: Reservation[] }> => {
    const response = await apiClient.get(`/guests/${id}`);
    return { ...response.data, reservations: response.data.reservations ?? [] };
  },
  createGuest: async (data: any): Promise<Guest> => {
    const response = await apiClient.post('/guests', data);
    return response.data.guest;
  },
  updateGuest: async (id: string, data: any): Promise<Guest> => {
    const response = await apiClient.put(`/guests/${id}`, data);
    return response.data.guest;
  },
};

export const housekeepingApi = {
  getTasks: async (params?: { status?: string; priority?: string }): Promise<HousekeepingTask[]> => {
    const response = await apiClient.get('/housekeeping/tasks', { params });
    return response.data.tasks ?? [];
  },
  createTask: async (data: any): Promise<HousekeepingTask> => {
    const response = await apiClient.post('/housekeeping/tasks', data);
    return response.data.task;
  },
  updateStatus: async (id: string, data: { status: string; checklist?: string; notes?: string }) => {
    const response = await apiClient.patch(`/housekeeping/tasks/${id}/status`, data);
    return response.data;
  },
};

export const restaurantApi = {
  getTables: async (): Promise<RestaurantTable[]> => {
    const response = await apiClient.get('/restaurant/tables');
    return response.data.tables ?? [];
  },
  getMenu: async (): Promise<MenuCategory[]> => {
    const response = await apiClient.get('/restaurant/menu');
    return response.data.categories ?? [];
  },
  getOrders: async (params?: { status?: string }): Promise<RestaurantOrder[]> => {
    const response = await apiClient.get('/restaurant/orders', { params });
    return response.data.orders ?? [];
  },
  createOrder: async (data: any): Promise<RestaurantOrder> => {
    const response = await apiClient.post('/restaurant/orders', data);
    return response.data.order;
  },
  chargeToRoom: async (orderId: string, roomId: string) => {
    const response = await apiClient.post(`/restaurant/orders/${orderId}/charge-to-room`, { room_id: roomId });
    return response.data;
  },
};

export const billingApi = {
  getFolio: async (id: string): Promise<GuestFolio> => {
    const response = await apiClient.get(`/billing/folios/${id}`);
    return response.data.folio;
  },
  addCharge: async (folioId: string, data: { type: string; description: string; amount: number }) => {
    const response = await apiClient.post(`/billing/folios/${folioId}/charge`, data);
    return response.data;
  },
  recordPayment: async (data: any) => {
    const response = await apiClient.post('/billing/payments', data);
    return response.data;
  },
  getInvoices: async (params?: { status?: string }): Promise<Invoice[]> => {
    const response = await apiClient.get('/billing/invoices', { params });
    return response.data.invoices ?? [];
  },
  getInvoiceById: async (id: string): Promise<{ invoice: Invoice; hotel: Hotel }> => {
    const response = await apiClient.get(`/billing/invoices/${id}`);
    return response.data;
  },
};

export const inventoryApi = {
  getItems: async (params?: { category?: string; low_stock?: string }): Promise<InventoryItem[]> => {
    const response = await apiClient.get('/inventory/items', { params });
    return response.data.items ?? [];
  },
  adjustStock: async (data: { item_id: string; type: string; quantity: number; reason?: string; department?: string }) => {
    const response = await apiClient.post('/inventory/adjust', data);
    return response.data;
  },
  getSuppliers: async (): Promise<Supplier[]> => {
    const response = await apiClient.get('/procurement/suppliers');
    return response.data.suppliers ?? [];
  },
  getPurchaseOrders: async (): Promise<PurchaseOrder[]> => {
    const response = await apiClient.get('/procurement/orders');
    return response.data.purchase_orders ?? [];
  },
  createPO: async (data: any): Promise<PurchaseOrder> => {
    const response = await apiClient.post('/procurement/orders', data);
    return response.data.purchase_order;
  },
  approvePO: async (id: string) => {
    const response = await apiClient.patch(`/procurement/orders/${id}/approve`);
    return response.data;
  },
};

export const maintenanceApi = {
  getRequests: async (params?: { status?: string }): Promise<MaintenanceRequest[]> => {
    const response = await apiClient.get('/maintenance', { params });
    return response.data.requests ?? [];
  },
  createRequest: async (data: any): Promise<MaintenanceRequest> => {
    const response = await apiClient.post('/maintenance', data);
    return response.data.request;
  },
  updateStatus: async (id: string, data: { status: string; cost?: number; release_room?: boolean }) => {
    const response = await apiClient.patch(`/maintenance/${id}/status`, data);
    return response.data;
  },
};

export const employeesApi = {
  getEmployees: async (params?: { department?: string }): Promise<Employee[]> => {
    const response = await apiClient.get('/employees', { params });
    return response.data.employees ?? [];
  },
  getShifts: async (): Promise<Shift[]> => {
    const response = await apiClient.get('/employees/shifts');
    return response.data.shifts ?? [];
  },
};

export const reportsApi = {
  getDailyBusinessReport: async (date?: string) => {
    const response = await apiClient.get('/reports/daily-business', { params: { date } });
    return response.data.report;
  },
};

export const settingsApi = {
  getHotel: async (): Promise<Hotel> => {
    const response = await apiClient.get('/settings/hotel');
    return response.data.hotel;
  },
  updateHotel: async (data: any): Promise<Hotel> => {
    const response = await apiClient.put('/settings/hotel', data);
    return response.data.hotel;
  },
  getAuditLogs: async (): Promise<AuditLogItem[]> => {
    const response = await apiClient.get('/settings/audit-logs');
    return response.data.audit_logs ?? [];
  },
  getNotifications: async (): Promise<NotificationItem[]> => {
    const response = await apiClient.get('/notifications');
    return response.data.notifications ?? [];
  },
  markNotificationRead: async (id: string) => {
    const response = await apiClient.patch(`/notifications/${id}/read`);
    return response.data;
  },
  getUsers: async (): Promise<User[]> => {
    const response = await apiClient.get('/settings/users');
    return response.data.users ?? [];
  },
  createUser: async (data: StaffAccountInput): Promise<User> => {
    const response = await apiClient.post('/settings/users', data);
    return response.data.user;
  },
  updateUser: async (id: string, data: StaffAccountInput): Promise<User> => {
    const response = await apiClient.put(`/settings/users/${id}`, data);
    return response.data.user;
  },
  deleteUser: async (id: string) => {
    const response = await apiClient.delete(`/settings/users/${id}`);
    return response.data;
  },
};

export interface StaffAccountInput {
  username: string;
  email: string;
  first_name: string;
  last_name: string;
  role: UserRole;
  access_pin?: string;
  is_active: boolean;
}

