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

export interface BusView {
  id: string;
  capacity: number;
  license: string;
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

export interface TokenPayload {
  userId: string;
  admin: boolean;
}
