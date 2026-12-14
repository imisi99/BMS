import type {
  BusView,
  InboxMessage,
  RideView,
  RouteView,
  SavedRoute,
  SavedStop,
  StopView,
  TokenPayload,
} from './types';

const API_BASE: string = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080';

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function request<T>(
  method: string,
  path: string,
  opts: { token?: string; body?: unknown } = {},
): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers: {
      'Content-Type': 'application/json',
      ...(opts.token ? { Authorization: `Bearer ${opts.token}` } : {}),
    },
    body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
  });
  const data = (await res.json().catch(() => ({}))) as { msg?: string };
  if (!res.ok) {
    throw new ApiError(res.status, data.msg ?? `Request failed (${res.status})`);
  }
  return data as T;
}

/** Decode a BMS JWT payload (no verification — the API verifies server-side). */
export function decodeToken(token: string): TokenPayload {
  try {
    const part = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/');
    const payload = JSON.parse(atob(part)) as Record<string, unknown>;
    return {
      userId: String(payload.user_id ?? payload.UserID ?? ''),
      admin: Boolean(payload.admin ?? payload.Admin ?? false),
    };
  } catch {
    return { userId: '', admin: false };
  }
}

const authed = (token: string) => ({ token });

export const api = {
  // Auth
  login: (username: string, password: string) =>
    request<{ token: string }>('POST', '/login', { body: { username, password } }),
  signup: (fullname: string, username: string, email: string, password: string) =>
    request<{ token: string }>('POST', '/signup', { body: { fullname, username, email, password } }),

  // Forgot password (OTP) flow
  forgotPassword: (email: string) =>
    request<{ msg: string }>('POST', '/forgot-password', { body: { email } }),
  verifyResetOtp: (email: string, otp: string) =>
    request<{ reset_token: string }>('POST', '/verify-reset-otp', { body: { email, otp } }),
  resetPassword: (resetToken: string, password: string) =>
    request('POST', '/reset-password', { body: { reset_token: resetToken, password } }),

  // Catalogue / discovery
  listStops: (token: string) => request<{ stops: StopView[] }>('GET', '/api/user/catalog/stops', authed(token)),
  listRoutes: (token: string) => request<{ routes: RouteView[] }>('GET', '/api/user/catalog/routes', authed(token)),
  getRoute: (token: string, routeId: string) =>
    request<{ route: RouteView }>('GET', `/api/user/catalog/route?route_id=${routeId}`, authed(token)),
  listRides: (token: string) => request<{ rides: RideView[] }>('GET', '/api/user/catalog/rides', authed(token)),
  listBuses: (token: string) => request<{ buses: BusView[] }>('GET', '/api/user/catalog/buses', authed(token)),

  // Ride lookup / live tracking
  getRide: (token: string, rideId: string) =>
    request<{ ride: RideView }>('GET', `/api/user/ride?ride_id=${rideId}`, authed(token)),
  findByRoute: (token: string, routeId: string) =>
    request<{ rides: RideView[] }>('GET', `/api/user/find-ride-route?route_id=${routeId}`, authed(token)),
  findByStops: (token: string, startId: string, stopId: string) =>
    request<{ rides: RideView[] }>(
      'GET',
      `/api/user/find-ride-stop?start_id=${startId}&stop_id=${stopId}`,
      authed(token),
    ),

  // Saved favourites
  getSavedRoutes: (token: string) => request<{ routes: SavedRoute[] }>('GET', '/api/user/routes', authed(token)),
  getSavedStops: (token: string) => request<{ stops: SavedStop[] }>('GET', '/api/user/stops', authed(token)),
  saveRoute: (token: string, routeId: string) =>
    request('PUT', '/api/user/save-route', { token, body: { routeid: routeId } }),
  saveStop: (token: string, stopId: string) =>
    request('PUT', '/api/user/save-stop', { token, body: { stopid: stopId } }),
  removeRoute: (token: string, routeId: string) =>
    request('DELETE', '/api/user/rem-route', { token, body: { routeid: routeId } }),
  removeStop: (token: string, stopId: string) =>
    request('DELETE', '/api/user/rem-stop', { token, body: { stopid: stopId } }),

  // Arrival alerts
  setNotify: (token: string, rideId: string, stopId: string, notify: number) =>
    request('POST', '/api/user/notify', { token, body: { rideid: rideId, stopid: stopId, notify } }),
  cancelNotify: (token: string, rideId: string, stopId: string) =>
    request('DELETE', '/api/user/notify', { token, body: { rideid: rideId, stopid: stopId } }),

  // Inbox
  getInbox: (token: string) => request<{ inbox: InboxMessage[] }>('GET', '/api/user/inbox', authed(token)),
  deleteMsg: (token: string, msgId: string) =>
    request('DELETE', '/api/user/del-msg', { token, body: { msgid: msgId } }),

  // Admin
  createAdmin: (token: string, fullname: string, username: string, email: string, password: string) =>
    request<{ id: string }>('POST', '/api/admin/create-admin', { token, body: { fullname, username, email, password } }),
  deleteAdmin: (token: string, userId: string) =>
    request('DELETE', '/api/admin/del-admin', { token, body: { userid: userId } }),
  createStop: (token: string, name: string, long: number, lat: number) =>
    request('POST', '/api/admin/create-stop', { token, body: { name, long, lat } }),
  createRoute: (token: string, name: string, stops: string[]) =>
    request('POST', '/api/admin/create-route', { token, body: { name, stops } }),
  createBus: (token: string, capacity: number, license: string) =>
    request<{ id: string }>('POST', '/api/admin/create-bus', { token, body: { capacity, license } }),
  deleteBus: (token: string, busId: string) =>
    request('DELETE', '/api/admin/del-bus', { token, body: { busid: busId } }),
  createRide: (token: string, busId: string, routeId: string) =>
    request('POST', '/api/admin/create-ride', { token, body: { busid: busId, routeid: routeId } }),
  updateRide: (
    token: string,
    rideId: string,
    payload: { capacity: number; longitude: number; latitude: number; nextstopid?: string },
  ) => request('PUT', '/api/admin/update-ride', { token, body: { rideid: rideId, ...payload } }),
};
