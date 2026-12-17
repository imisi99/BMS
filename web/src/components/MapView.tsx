import L from 'leaflet';
import 'leaflet/dist/leaflet.css';
import { useCallback, useEffect, useRef, useState } from 'react';

export interface MapPoint {
  lat: number;
  lng: number;
  label: string;
  isNext?: boolean;
}

interface Props {
  stops: MapPoint[];
  ridePosition?: { lat: number; lng: number } | null;
  busLabel?: string;
  height?: number;
}

const busSvg = `
<svg class="bus-svg" width="40" height="40" viewBox="0 0 40 40" aria-hidden="true">
  <polygon points="20,1 24,8 16,8" fill="#dc2626" stroke="#ffffff" stroke-width="1.2" stroke-linejoin="round"/>
  <rect x="12" y="7" width="16" height="27" rx="5" fill="#2563eb" stroke="#ffffff" stroke-width="2"/>
  <rect x="15" y="10" width="10" height="5" rx="1.5" fill="#bfdbfe"/>
  <rect x="15" y="27" width="10" height="4" rx="1.5" fill="#1e40af"/>
  <circle cx="17" cy="19" r="1.7" fill="#93c5fd"/>
  <circle cx="23" cy="19" r="1.7" fill="#93c5fd"/>
  <circle cx="17" cy="23.5" r="1.7" fill="#93c5fd"/>
  <circle cx="23" cy="23.5" r="1.7" fill="#93c5fd"/>
  <rect x="9.5" y="13" width="3" height="6" rx="1.2" fill="#111827"/>
  <rect x="27.5" y="13" width="3" height="6" rx="1.2" fill="#111827"/>
  <rect x="9.5" y="24" width="3" height="6" rx="1.2" fill="#111827"/>
  <rect x="27.5" y="24" width="3" height="6" rx="1.2" fill="#111827"/>
</svg>`;

function busIcon(headingDeg: number): L.DivIcon {
  return L.divIcon({
    className: 'bus-div-icon',
    html: `<div class="bus-marker"><span class="bus-pulse"></span><span class="bus-icon" style="transform: rotate(${headingDeg}deg)">${busSvg}</span></div>`,
    iconSize: [40, 40],
    iconAnchor: [20, 20],
    popupAnchor: [0, -20],
  });
}

function bearingDeg(from: L.LatLng, to: L.LatLng): number {
  const toRad = (d: number) => (d * Math.PI) / 180;
  const lat1 = toRad(from.lat);
  const lat2 = toRad(to.lat);
  const dLon = toRad(to.lng - from.lng);
  const y = Math.sin(dLon) * Math.cos(lat2);
  const x = Math.cos(lat1) * Math.sin(lat2) - Math.sin(lat1) * Math.cos(lat2) * Math.cos(dLon);
  return (Math.atan2(y, x) * 180) / Math.PI;
}

const ANIMATION_MS = 1800;

/**
 * Interactive Leaflet map: route polyline + stop markers (next stop
 * highlighted), and a bus marker that rotates toward its direction of
 * travel and animates smoothly between GPS polls. "Follow bus" keeps the
 * camera centred on the bus as it moves.
 */
export default function MapView({ stops, ridePosition, busLabel, height = 380 }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<L.Map | null>(null);
  const stopsLayerRef = useRef<L.LayerGroup | null>(null);
  const busMarkerRef = useRef<L.Marker | null>(null);
  const animRef = useRef<number | null>(null);
  const headingRef = useRef(0);
  const [follow, setFollow] = useState(false);
  const followRef = useRef(false);

  useEffect(() => {
    followRef.current = follow;
    if (follow && busMarkerRef.current && mapRef.current) {
      mapRef.current.panTo(busMarkerRef.current.getLatLng());
    }
  }, [follow]);

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;
    const map = L.map(containerRef.current).setView([6.45, 3.4], 12);
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; OpenStreetMap contributors',
    }).addTo(map);
    stopsLayerRef.current = L.layerGroup().addTo(map);
    mapRef.current = map;
    return () => {
      if (animRef.current !== null) cancelAnimationFrame(animRef.current);
      map.remove();
      mapRef.current = null;
      stopsLayerRef.current = null;
      busMarkerRef.current = null;
    };
  }, []);

  const fitToStops = useCallback(() => {
    const map = mapRef.current;
    if (!map) return;
    const bounds: L.LatLngExpression[] = stops.map((s) => [s.lat, s.lng]);
    if (busMarkerRef.current) bounds.push(busMarkerRef.current.getLatLng());
    if (bounds.length > 0) {
      map.fitBounds(L.latLngBounds(bounds), { padding: [28, 28] });
    }
  }, [stops]);

  useEffect(() => {
    const layer = stopsLayerRef.current;
    if (!layer) return;
    layer.clearLayers();

    if (stops.length > 1) {
      const line = stops.map((s) => [s.lat, s.lng] as L.LatLngExpression);
      L.polyline(line, { color: '#2563eb', weight: 3 }).addTo(layer);
    }
    for (const s of stops) {
      L.circleMarker([s.lat, s.lng], {
        radius: s.isNext ? 9 : 6,
        color: s.isNext ? '#14532d' : '#111827',
        weight: 2,
        fillColor: s.isNext ? '#22c55e' : '#f59e0b',
        fillOpacity: 1,
      })
        .bindPopup(s.isNext ? `${s.label} • next stop` : s.label)
        .addTo(layer);
    }
    fitToStops();
  }, [stops, fitToStops]);

  const rideLat = ridePosition?.lat;
  const rideLng = ridePosition?.lng;

  useEffect(() => {
    const map = mapRef.current;
    if (!map || rideLat === undefined || rideLng === undefined) return;
    if (rideLat === 0 && rideLng === 0) return;

    const target = L.latLng(rideLat, rideLng);

    if (!busMarkerRef.current) {
      const marker = L.marker(target, { icon: busIcon(headingRef.current) }).addTo(map);
      if (busLabel) marker.bindPopup(busLabel);
      busMarkerRef.current = marker;
      if (stops.length === 0) {
        map.setView(target, Math.max(map.getZoom(), 13));
      }
      return;
    }

    const marker = busMarkerRef.current;
    const from = marker.getLatLng();
    if (from.equals(target)) return;

    // Rotate toward the direction of travel when the bus actually moved.
    if (from.distanceTo(target) > 5) {
      headingRef.current = bearingDeg(from, target);
      marker.setIcon(busIcon(headingRef.current));
    }

    if (animRef.current !== null) cancelAnimationFrame(animRef.current);
    const startTime = performance.now();
    const step = (now: number) => {
      const t = Math.min(1, (now - startTime) / ANIMATION_MS);
      const lat = from.lat + (target.lat - from.lat) * t;
      const lng = from.lng + (target.lng - from.lng) * t;
      const pos = L.latLng(lat, lng);
      marker.setLatLng(pos);
      if (followRef.current) {
        map.panTo(pos, { animate: false });
      }
      if (t < 1) {
        animRef.current = requestAnimationFrame(step);
      } else {
        animRef.current = null;
      }
    };
    animRef.current = requestAnimationFrame(step);
  }, [rideLat, rideLng, stops.length]);

  useEffect(() => {
    const marker = busMarkerRef.current;
    if (marker && busLabel) {
      marker.bindPopup(busLabel);
      const popup = marker.getPopup();
      if (popup && marker.isPopupOpen()) {
        popup.setContent(busLabel);
      }
    }
  }, [busLabel]);

  return (
    <div style={{ position: 'relative' }}>
      <div ref={containerRef} style={{ height, width: '100%', borderRadius: 12, overflow: 'hidden' }} />
      <button
        type="button"
        className="map-follow-btn"
        onClick={() => setFollow((f) => !f)}
        title="Keep the map centred on the bus as it moves"
      >
        {follow ? '🎯 Following bus' : '🎯 Follow bus'}
      </button>
      <button
        type="button"
        className="map-follow-btn"
        style={{ right: 118 }}
        onClick={fitToStops}
        title="Fit the whole route in view"
      >
        Fit route
      </button>
    </div>
  );
}
