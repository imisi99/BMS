import { useEffect, useRef, useState } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import MapView, { Callout, Marker, Polyline } from 'react-native-maps';
import type { RideView, RouteStopView } from './api';

interface Props {
  stops: RouteStopView[];
  ride: RideView | null;
  selectedStopId: string;
  onSelectStop: (stopId: string) => void;
}

function bearingDeg(
  from: { latitude: number; longitude: number },
  to: { latitude: number; longitude: number },
): number {
  const toRad = (d: number) => (d * Math.PI) / 180;
  const lat1 = toRad(from.latitude);
  const lat2 = toRad(to.latitude);
  const dLon = toRad(to.longitude - from.longitude);
  const y = Math.sin(dLon) * Math.cos(lat2);
  const x = Math.cos(lat1) * Math.sin(lat2) - Math.sin(lat1) * Math.cos(lat2) * Math.cos(dLon);
  return (Math.atan2(y, x) * 180) / Math.PI;
}

/**
 * Interactive native map for a ride: route polyline, tappable stop markers
 * (tapping a callout selects that stop for the arrival alert), and a bus
 * marker that rotates toward its heading and animates between GPS polls.
 * "Follow bus" keeps the camera centred on the bus.
 */
export default function RideMap({ stops, ride, selectedStopId, onSelectStop }: Props) {
  // react-native-maps ref types vary by version; use loose refs.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const mapRef = useRef<any>(null);
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const busMarkerRef = useRef<any>(null);
  const prevCoordRef = useRef<{ latitude: number; longitude: number } | null>(null);
  const fittedKeyRef = useRef('');
  const [heading, setHeading] = useState(0);
  const [follow, setFollow] = useState(false);

  const hasRidePos = !!ride && (ride.latitude !== 0 || ride.longitude !== 0);
  const rideCoord = hasRidePos
    ? { latitude: ride.latitude, longitude: ride.longitude }
    : null;

  const stopCoords = stops.map((s) => ({ latitude: s.latitude, longitude: s.longitude }));

  const fitRoute = () => {
    if (!mapRef.current) return;
    const coords = [...stopCoords, ...(rideCoord ? [rideCoord] : [])];
    if (coords.length > 0) {
      mapRef.current.fitToCoordinates(coords, {
        edgePadding: { top: 56, right: 56, bottom: 56, left: 56 },
        animated: true,
      });
    }
  };

  // Fit the whole route once stops load (or when a different route loads).
  const routeKey = stops.length ? `${stops[0].stop_id}-${stops[stops.length - 1].stop_id}-${stops.length}` : '';
  useEffect(() => {
    if (routeKey && fittedKeyRef.current !== routeKey) {
      fittedKeyRef.current = routeKey;
      // Slight delay so the native map is laid out before fitting.
      const id = setTimeout(fitRoute, 350);
      return () => clearTimeout(id);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [routeKey]);

  // Animate + rotate the bus marker whenever a new GPS poll arrives.
  useEffect(() => {
    if (!rideCoord) return;
    const prev = prevCoordRef.current;
    if (prev) {
      const moved =
        Math.abs(prev.latitude - rideCoord.latitude) > 1e-6 ||
        Math.abs(prev.longitude - rideCoord.longitude) > 1e-6;
      if (moved) {
        setHeading(bearingDeg(prev, rideCoord));
        busMarkerRef.current?.animateMarkerToCoordinate?.(rideCoord, 2500);
        if (follow) {
          mapRef.current?.animateToRegion(
            { ...rideCoord, latitudeDelta: 0.012, longitudeDelta: 0.012 },
            600,
          );
        }
      }
    }
    prevCoordRef.current = rideCoord;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [rideCoord?.latitude, rideCoord?.longitude]);

  const toggleFollow = () => {
    const next = !follow;
    setFollow(next);
    if (next && rideCoord) {
      mapRef.current?.animateToRegion(
        { ...rideCoord, latitudeDelta: 0.012, longitudeDelta: 0.012 },
        600,
      );
    }
  };

  if (stops.length === 0 && !rideCoord) {
    return null;
  }

  const initialRegion = stopCoords.length
    ? { ...stopCoords[0], latitudeDelta: 0.08, longitudeDelta: 0.08 }
    : rideCoord
      ? { ...rideCoord, latitudeDelta: 0.03, longitudeDelta: 0.03 }
      : { latitude: 6.45, longitude: 3.4, latitudeDelta: 0.1, longitudeDelta: 0.1 };

  return (
    <View style={styles.container}>
      <MapView
        ref={mapRef}
        style={styles.map}
        initialRegion={initialRegion}
        showsCompass
        showsScale
        toolbarEnabled
        loadingEnabled
      >
        {stopCoords.length > 1 && (
          <Polyline coordinates={stopCoords} strokeWidth={3} strokeColor="#2563eb" />
        )}

        {stops.map((s) => {
          const isNext = ride?.next_stop_id === s.stop_id;
          const isSelected = selectedStopId === s.stop_id;
          return (
            <Marker
              key={s.stop_id}
              coordinate={{ latitude: s.latitude, longitude: s.longitude }}
              title={`${s.position}. ${s.name}`}
              description={isNext ? 'Next stop — tap to alert here' : 'Tap to alert here'}
              pinColor={isNext ? '#16a34a' : isSelected ? '#2563eb' : '#f59e0b'}
              onCalloutPress={() => onSelectStop(s.stop_id)}
            >
              <Callout>
                <View style={styles.callout}>
                  <Text style={styles.calloutTitle}>
                    {s.position}. {s.name}
                  </Text>
                  <Text style={styles.calloutText}>
                    {isNext ? 'Next stop' : 'Alert destination'} — tap to select
                  </Text>
                </View>
              </Callout>
            </Marker>
          );
        })}

        {rideCoord && (
          <Marker
            ref={busMarkerRef}
            coordinate={rideCoord}
            rotation={heading}
            anchor={{ x: 0.5, y: 0.5 }}
            zIndex={10}
            title={ride?.route_name || 'Bus'}
            description={`Next: ${ride?.next_stop || '—'} • ${ride?.available ?? 0} seats free`}
          >
            <View style={styles.busMarker}>
              <Text style={styles.busEmoji}>🚌</Text>
            </View>
          </Marker>
        )}
      </MapView>

      <View style={styles.controls}>
        <Pressable
          style={[styles.controlBtn, follow && styles.controlBtnActive]}
          onPress={toggleFollow}
        >
          <Text style={styles.controlText}>{follow ? '🎯 Following' : '🎯 Follow bus'}</Text>
        </Pressable>
        <Pressable style={styles.controlBtn} onPress={fitRoute}>
          <Text style={styles.controlText}>Fit route</Text>
        </Pressable>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { height: 340, borderRadius: 12, overflow: 'hidden', marginBottom: 12 },
  map: { flex: 1 },
  controls: {
    position: 'absolute', top: 10, right: 10, gap: 8, alignItems: 'flex-end',
  },
  controlBtn: {
    backgroundColor: '#fff', borderRadius: 999, paddingVertical: 8, paddingHorizontal: 14,
    shadowColor: '#000', shadowOpacity: 0.2, shadowRadius: 4, shadowOffset: { width: 0, height: 1 }, elevation: 3,
  },
  controlBtnActive: { backgroundColor: '#dbeafe' },
  controlText: { fontSize: 13, fontWeight: '700', color: '#111827' },
  busMarker: {
    width: 44, height: 44, borderRadius: 22, backgroundColor: '#fff',
    borderWidth: 2, borderColor: '#2563eb', alignItems: 'center', justifyContent: 'center',
    shadowColor: '#000', shadowOpacity: 0.3, shadowRadius: 4, shadowOffset: { width: 0, height: 2 }, elevation: 4,
  },
  busEmoji: { fontSize: 24 },
  callout: { padding: 6, minWidth: 140 },
  calloutTitle: { fontWeight: '800', fontSize: 14 },
  calloutText: { color: '#6b7280', fontSize: 12, marginTop: 2 },
});
