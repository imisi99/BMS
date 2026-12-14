import { Platform } from 'react-native';

export interface StopView {
  id: string;
  name: string;
  latitude: number;
  longitude: number;
}

export interface RouteStopView {
  stop_id: string;
  name: string;
  position: number;
  latitude: number;
  longitude: number;
}

export interface RouteView {
  route_id: string;
  name: string;
  stops: RouteStopView[];
}

export interface RideView {
  ride_id: string;
  route_id: string;
  route_name: string;
  next_stop_id: string;
  next_stop: string;
  available: number;
  bus_capacity: number;
  latitude: number;
  longitude: number;
}

export interface SavedRoute {
  route_id: string;
  name: string;
  start: string;
  stop: string;
}

export interface SavedStop {
  stop_id: string;
  name: string;
}

export interface InboxMessage {
  msg_id: string;
  msg: string;
  received_at: string;
}

// Override with EXPO_PUBLIC_API_BASE_URL, e.g. your machine's LAN IP when
// running on a physical phone:  EXPO_PUBLIC_API_BASE_URL=http://192.168.1.10:8080
// Defaults: Android emulator reaches the host via 10.0.2.2; iOS simulator
// and web use localhost.
const envBase =
  (globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env
    ?.EXPO_PUBLIC_API_BASE_URL;
export const API_BASE =
  envBase ?? (Platform.OS === 'android' ? 'http://10.0.2.2:8080' : 'http://localhost:8080');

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
    throw new Error(data.msg ?? `Request failed (${res.status})`);
  }
  return data as T;
}

const authed = (token: string) => ({ token });

export const api = {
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

  listStops: (token: string) => request<{ stops: StopView[] }>('GET', '/api/user/catalog/stops', authed(token)),
  listRoutes: (token: string) => request<{ routes: RouteView[] }>('GET', '/api/user/catalog/routes', authed(token)),
  getRoute: (token: string, routeId: string) =>
    request<{ route: RouteView }>('GET', `/api/user/catalog/route?route_id=${routeId}`, authed(token)),
  listRides: (token: string) => request<{ rides: RideView[] }>('GET', '/api/user/catalog/rides', authed(token)),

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

  setNotify: (token: string, rideId: string, stopId: string, notify: number) =>
    request('POST', '/api/user/notify', { token, body: { rideid: rideId, stopid: stopId, notify } }),
  cancelNotify: (token: string, rideId: string, stopId: string) =>
    request('DELETE', '/api/user/notify', { token, body: { rideid: rideId, stopid: stopId } }),

  getInbox: (token: string) => request<{ inbox: InboxMessage[] }>('GET', '/api/user/inbox', authed(token)),
  deleteMsg: (token: string, msgId: string) =>
    request('DELETE', '/api/user/del-msg', { token, body: { msgid: msgId } }),
};
