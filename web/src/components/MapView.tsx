import L from 'leaflet';
import 'leaflet/dist/leaflet.css';
import { useEffect, useRef } from 'react';

export interface MapPoint {
  lat: number;
  lng: number;
  label: string;
}

interface Props {
  stops: MapPoint[];
  ridePosition?: { lat: number; lng: number } | null;
  height?: number;
}

/** Leaflet map showing the route polyline + stops, and the live bus position. */
export default function MapView({ stops, ridePosition, height = 320 }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<L.Map | null>(null);
  const layerRef = useRef<L.LayerGroup | null>(null);

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;
    const map = L.map(containerRef.current).setView([6.45, 3.4], 12);
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; OpenStreetMap contributors',
    }).addTo(map);
    layerRef.current = L.layerGroup().addTo(map);
    mapRef.current = map;
    return () => {
      map.remove();
      mapRef.current = null;
      layerRef.current = null;
    };
  }, []);

  useEffect(() => {
    const map = mapRef.current;
    const layer = layerRef.current;
    if (!map || !layer) return;
    layer.clearLayers();

    const bounds: L.LatLngExpression[] = [];
    if (stops.length > 1) {
      const line = stops.map((s) => [s.lat, s.lng] as L.LatLngExpression);
      L.polyline(line, { color: '#2563eb', weight: 3 }).addTo(layer);
      bounds.push(...line);
    }
    for (const s of stops) {
      L.circleMarker([s.lat, s.lng], { radius: 6, color: '#111827', fillColor: '#f59e0b', fillOpacity: 1 })
        .bindPopup(s.label)
        .addTo(layer);
    }
    if (ridePosition && (ridePosition.lat !== 0 || ridePosition.lng !== 0)) {
      L.circleMarker([ridePosition.lat, ridePosition.lng], {
        radius: 10,
        color: '#ffffff',
        weight: 2,
        fillColor: '#dc2626',
        fillOpacity: 1,
      })
        .bindPopup('Bus (live position)')
        .addTo(layer);
      bounds.push([ridePosition.lat, ridePosition.lng]);
    }
    if (bounds.length > 0) {
      map.fitBounds(L.latLngBounds(bounds), { padding: [24, 24] });
    }
  }, [stops, ridePosition]);

  return <div ref={containerRef} style={{ height, width: '100%', borderRadius: 12 }} />;
}
