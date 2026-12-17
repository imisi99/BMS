import AsyncStorage from '@react-native-async-storage/async-storage';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useState } from 'react';
import {
  ActivityIndicator,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';
import { api, type InboxMessage, type RideView, type RouteStopView, type RouteView, type SavedRoute, type SavedStop, type StopView } from './src/api';
import RideMap from './src/RideMap';

const TOKEN_KEY = 'bms_token';
type Tab = 'catalog' | 'search' | 'saved' | 'inbox';

function errMsg(e: unknown): string {
  return e instanceof Error ? e.message : 'Something went wrong';
}

export default function App() {
  const [token, setToken] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    AsyncStorage.getItem(TOKEN_KEY)
      .then((t) => setToken(t ?? ''))
      .catch(() => setToken(''))
      .finally(() => setLoading(false));
  }, []);

  const handleToken = async (t: string) => {
    await AsyncStorage.setItem(TOKEN_KEY, t).catch(() => undefined);
    setToken(t);
  };
  const logout = async () => {
    await AsyncStorage.removeItem(TOKEN_KEY).catch(() => undefined);
    setToken('');
  };

  if (loading) {
    return (
      <View style={styles.center}>
        <ActivityIndicator size="large" />
      </View>
    );
  }
  return (
    <View style={styles.fill}>
      <StatusBar style="dark" />
      {!token ? <AuthPage onToken={handleToken} /> : <Main token={token} onLogout={logout} />}
    </View>
  );
}

function AuthPage({ onToken }: { onToken: (t: string) => void }) {
  const [mode, setMode] = useState<'login' | 'signup' | 'forgot'>('login');
  const [fullname, setFullname] = useState('');
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  // Forgot-password steps: 0 = enter email, 1 = enter code + new password.
  const [forgotStep, setForgotStep] = useState(0);
  const [otp, setOtp] = useState('');
  const [newPassword, setNewPassword] = useState('');

  const submit = async () => {
    setBusy(true);
    setError('');
    setNotice('');
    try {
      if (mode === 'forgot') {
        if (forgotStep === 0) {
          const res = await api.forgotPassword(email.trim());
          setNotice(res.msg);
          setForgotStep(1);
        } else {
          const { reset_token } = await api.verifyResetOtp(email.trim(), otp.trim());
          await api.resetPassword(reset_token, newPassword);
          setMode('login');
          setForgotStep(0);
          setOtp('');
          setNewPassword('');
          setNotice('Password changed successfully. Please log in with your new password.');
        }
        return;
      }
      const res =
        mode === 'login'
          ? await api.login(username.trim(), password)
          : await api.signup(fullname.trim(), username.trim(), email.trim(), password);
      onToken(res.token);
    } catch (e) {
      setError(errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  const buttonLabel = busy
    ? 'Please wait…'
    : mode === 'forgot'
      ? forgotStep === 0
        ? 'Send reset code'
        : 'Reset password'
      : mode === 'login'
        ? 'Log in'
        : 'Sign up';

  return (
    <ScrollView contentContainerStyle={styles.auth}>
      <Text style={styles.logo}>🚌 BMS</Text>
      <Text style={styles.muted}>Find your ride, track it live, get alerted before your stop.</Text>
      {error ? <Text style={styles.error}>{error}</Text> : null}
      {notice ? <Text style={styles.notice}>{notice}</Text> : null}

      {mode === 'forgot' ? (
        forgotStep === 0 ? (
          <TextInput
            style={styles.input}
            placeholder="Account email"
            autoCapitalize="none"
            keyboardType="email-address"
            value={email}
            onChangeText={setEmail}
          />
        ) : (
          <>
            <Text style={styles.muted}>Enter the 6-digit code sent to {email} and choose a new password (8+ characters).</Text>
            <TextInput
              style={styles.input}
              placeholder="Reset code"
              keyboardType="number-pad"
              autoComplete="sms-otp"
              value={otp}
              onChangeText={setOtp}
            />
            <TextInput
              style={styles.input}
              placeholder="New password"
              secureTextEntry
              value={newPassword}
              onChangeText={setNewPassword}
            />
          </>
        )
      ) : (
        <>
          {mode === 'signup' && (
            <>
              <TextInput style={styles.input} placeholder="Full name" value={fullname} onChangeText={setFullname} />
              <TextInput
                style={styles.input}
                placeholder="Email"
                autoCapitalize="none"
                keyboardType="email-address"
                value={email}
                onChangeText={setEmail}
              />
            </>
          )}
          <TextInput
            style={styles.input}
            placeholder={mode === 'login' ? 'Username or email' : 'Username'}
            autoCapitalize="none"
            value={username}
            onChangeText={setUsername}
          />
          <TextInput
            style={styles.input}
            placeholder="Password"
            secureTextEntry
            value={password}
            onChangeText={setPassword}
          />
        </>
      )}

      <Pressable style={styles.primaryBtn} onPress={submit} disabled={busy}>
        <Text style={styles.primaryBtnText}>{buttonLabel}</Text>
      </Pressable>

      {mode === 'forgot' ? (
        <Pressable
          onPress={() => {
            setMode('login');
            setForgotStep(0);
            setError('');
            setNotice('');
          }}
        >
          <Text style={styles.link}>Back to log in</Text>
        </Pressable>
      ) : (
        <>
          <Pressable
            onPress={() => {
              setMode(mode === 'login' ? 'signup' : 'login');
              setError('');
              setNotice('');
            }}
          >
            <Text style={styles.link}>{mode === 'login' ? 'No account? Create one' : 'Already registered? Log in'}</Text>
          </Pressable>
          {mode === 'login' && (
            <Pressable
              onPress={() => {
                setMode('forgot');
                setForgotStep(0);
                setError('');
                setNotice('');
              }}
            >
              <Text style={styles.link}>Forgot password?</Text>
            </Pressable>
          )}
        </>
      )}
    </ScrollView>
  );
}

function Main({ token, onLogout }: { token: string; onLogout: () => void }) {
  const [tab, setTab] = useState<Tab>('catalog');
  const [stops, setStops] = useState<StopView[]>([]);
  const [routes, setRoutes] = useState<RouteView[]>([]);
  const [rides, setRides] = useState<RideView[]>([]);
  const [selectedRideId, setSelectedRideId] = useState<string | null>(null);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  const loadCatalog = useCallback(async () => {
    try {
      const [s, r, rd] = await Promise.all([api.listStops(token), api.listRoutes(token), api.listRides(token)]);
      setStops(s.stops ?? []);
      setRoutes(r.routes ?? []);
      setRides(rd.rides ?? []);
      setError('');
    } catch (e) {
      setError(errMsg(e));
    }
  }, [token]);

  useEffect(() => {
    void loadCatalog();
  }, [loadCatalog]);

  const act = async (fn: () => Promise<unknown>, success: string) => {
    setError('');
    setNotice('');
    try {
      await fn();
      if (success) setNotice(success);
    } catch (e) {
      setError(errMsg(e));
    }
  };

  const tabs: { id: Tab; label: string }[] = [
    { id: 'catalog', label: 'Catalogue' },
    { id: 'search', label: 'Find ride' },
    { id: 'saved', label: 'Saved' },
    { id: 'inbox', label: 'Inbox' },
  ];

  return (
    <View style={styles.fill}>
      <View style={styles.header}>
        <Text style={styles.headerTitle}>🚌 BMS</Text>
        <Pressable onPress={onLogout}>
          <Text style={styles.headerLink}>Log out</Text>
        </Pressable>
      </View>

      <ScrollView contentContainerStyle={styles.body}>
        {error ? <Text style={styles.error}>{error}</Text> : null}
        {notice ? <Text style={styles.notice}>{notice}</Text> : null}

        {selectedRideId ? (
          <RideDetail token={token} rideId={selectedRideId} onBack={() => setSelectedRideId(null)} act={act} />
        ) : tab === 'catalog' ? (
          <Catalog token={token} stops={stops} routes={routes} rides={rides} onViewRide={setSelectedRideId} act={act} reload={loadCatalog} />
        ) : tab === 'search' ? (
          <Search token={token} stops={stops} routes={routes} onViewRide={setSelectedRideId} act={act} />
        ) : tab === 'saved' ? (
          <Saved token={token} act={act} />
        ) : (
          <Inbox token={token} act={act} />
        )}
      </ScrollView>

      {!selectedRideId && (
        <View style={styles.tabbar}>
          {tabs.map((t) => (
            <Pressable key={t.id} style={styles.tab} onPress={() => setTab(t.id)}>
              <Text style={[styles.tabText, tab === t.id && styles.tabTextActive]}>{t.label}</Text>
            </Pressable>
          ))}
        </View>
      )}
    </View>
  );
}

type ActFn = (fn: () => Promise<unknown>, success: string) => Promise<void>;

function RideCard({
  ride,
  onView,
  onSaveRoute,
}: {
  ride: RideView;
  onView: (id: string) => void;
  onSaveRoute?: (routeId: string) => void;
}) {
  return (
    <View style={styles.card}>
      <Text style={styles.cardTitle}>{ride.route_name || 'Ride'}</Text>
      <Text style={styles.muted}>
        Next stop: {ride.next_stop || '—'} · {ride.latitude.toFixed(3)}, {ride.longitude.toFixed(3)}
      </Text>
      <Text style={ride.available > 0 ? styles.badgeOk : styles.badgeFull}>
        {ride.available > 0 ? `${ride.available} seats available` : 'Full'}
      </Text>
      <View style={styles.row}>
        <Pressable style={styles.smallBtn} onPress={() => onView(ride.ride_id)}>
          <Text style={styles.smallBtnText}>View live</Text>
        </Pressable>
        {onSaveRoute ? (
          <Pressable style={styles.smallBtnGhost} onPress={() => onSaveRoute(ride.route_id)}>
            <Text>Save route</Text>
          </Pressable>
        ) : null}
      </View>
    </View>
  );
}

function Catalog({
  token,
  stops,
  routes,
  rides,
  onViewRide,
  act,
  reload,
}: {
  token: string;
  stops: StopView[];
  routes: RouteView[];
  rides: RideView[];
  onViewRide: (id: string) => void;
  act: ActFn;
  reload: () => Promise<void>;
}) {
  return (
    <View>
      <View style={styles.rowBetween}>
        <Text style={styles.h2}>Catalogue</Text>
        <Pressable style={styles.smallBtnGhost} onPress={() => void reload()}>
          <Text>Refresh</Text>
        </Pressable>
      </View>

      <Text style={styles.h3}>🚌 Rides available now</Text>
      {rides.length === 0 ? (
        <Text style={styles.muted}>No rides yet.</Text>
      ) : (
        rides.map((r) => (
          <RideCard
            key={r.ride_id}
            ride={r}
            onView={onViewRide}
            onSaveRoute={(id) => void act(() => api.saveRoute(token, id), 'Route saved.')}
          />
        ))
      )}

      <Text style={styles.h3}>🛣️ Routes</Text>
      {routes.length === 0 ? (
        <Text style={styles.muted}>No routes yet.</Text>
      ) : (
        routes.map((route) => (
          <View key={route.route_id} style={styles.card}>
            <Text style={styles.cardTitle}>{route.name}</Text>
            <Text style={styles.muted}>{route.stops.map((s) => s.name).join(' → ') || 'No stops'}</Text>
            <Pressable
              style={styles.smallBtnGhost}
              onPress={() => void act(() => api.saveRoute(token, route.route_id), 'Route saved.')}
            >
              <Text>Save route</Text>
            </Pressable>
          </View>
        ))
      )}

      <Text style={styles.h3}>🚏 Stops</Text>
      {stops.length === 0 ? (
        <Text style={styles.muted}>No stops yet.</Text>
      ) : (
        stops.map((stop) => (
          <View key={stop.id} style={styles.card}>
            <Text style={styles.cardTitle}>{stop.name}</Text>
            <Text style={styles.muted}>
              {stop.latitude.toFixed(4)}, {stop.longitude.toFixed(4)}
            </Text>
            <Pressable
              style={styles.smallBtnGhost}
              onPress={() => void act(() => api.saveStop(token, stop.id), 'Stop saved.')}
            >
              <Text>Save stop</Text>
            </Pressable>
          </View>
        ))
      )}
    </View>
  );
}

function Chip({ label, selected, onPress }: { label: string; selected: boolean; onPress: () => void }) {
  return (
    <Pressable onPress={onPress} style={[styles.chip, selected && styles.chipSelected]}>
      <Text style={selected ? styles.chipTextSelected : undefined}>{label}</Text>
    </Pressable>
  );
}

function Search({
  token,
  stops,
  routes,
  onViewRide,
  act,
}: {
  token: string;
  stops: StopView[];
  routes: RouteView[];
  onViewRide: (id: string) => void;
  act: ActFn;
}) {
  const [mode, setMode] = useState<'route' | 'stops'>('stops');
  const [routeId, setRouteId] = useState('');
  const [startId, setStartId] = useState('');
  const [stopId, setStopId] = useState('');
  const [results, setResults] = useState<RideView[] | null>(null);

  const run = () => {
    void act(async () => {
      const res =
        mode === 'route' ? await api.findByRoute(token, routeId) : await api.findByStops(token, startId, stopId);
      setResults(res.rides ?? []);
    }, '');
  };

  return (
    <View>
      <Text style={styles.h2}>Find a ride</Text>
      <View style={styles.row}>
        <Chip label="Start → destination" selected={mode === 'stops'} onPress={() => setMode('stops')} />
        <Chip label="By route" selected={mode === 'route'} onPress={() => setMode('route')} />
      </View>

      {mode === 'route' ? (
        <View>
          <Text style={styles.label}>Route</Text>
          <View style={styles.chips}>
            {routes.map((r) => (
              <Chip key={r.route_id} label={r.name} selected={routeId === r.route_id} onPress={() => setRouteId(r.route_id)} />
            ))}
          </View>
        </View>
      ) : (
        <View>
          <Text style={styles.label}>From stop</Text>
          <View style={styles.chips}>
            {stops.map((s) => (
              <Chip key={s.id} label={s.name} selected={startId === s.id} onPress={() => setStartId(s.id)} />
            ))}
          </View>
          <Text style={styles.label}>To stop</Text>
          <View style={styles.chips}>
            {stops.map((s) => (
              <Chip key={s.id} label={s.name} selected={stopId === s.id} onPress={() => setStopId(s.id)} />
            ))}
          </View>
        </View>
      )}

      <Pressable
        style={[styles.primaryBtn, ((mode === 'route' && !routeId) || (mode === 'stops' && (!startId || !stopId))) && styles.disabled]}
        disabled={mode === 'route' ? !routeId : !startId || !stopId}
        onPress={run}
      >
        <Text style={styles.primaryBtnText}>Search rides</Text>
      </Pressable>

      {results !== null && (
        <View>
          <Text style={styles.h3}>Results ({results.length})</Text>
          {results.length === 0 ? (
            <Text style={styles.muted}>No rides match that journey right now.</Text>
          ) : (
            results.map((r) => <RideCard key={r.ride_id} ride={r} onView={onViewRide} />)
          )}
        </View>
      )}
    </View>
  );
}

function RideDetail({
  token,
  rideId,
  onBack,
  act,
}: {
  token: string;
  rideId: string;
  onBack: () => void;
  act: ActFn;
}) {
  const [ride, setRide] = useState<RideView | null>(null);
  const [routeStops, setRouteStops] = useState<RouteStopView[]>([]);
  const [notifyStopId, setNotifyStopId] = useState('');
  const [notifyCount, setNotifyCount] = useState(1);

  useEffect(() => {
    let cancelled = false;
    const load = async (withRoute: boolean) => {
      try {
        const { ride: r } = await api.getRide(token, rideId);
        if (cancelled) return;
        setRide(r);
        if (withRoute && r.route_id) {
          const { route } = await api.getRoute(token, r.route_id);
          if (!cancelled) setRouteStops(route.stops);
        }
      } catch {
        /* transient polling errors are ignored */
      }
    };
    void load(true);
    const id = setInterval(() => void load(false), 5000);
    return () => {
      cancelled = true;
      clearInterval(id);
    };
  }, [token, rideId]);

  return (
    <View>
      <Pressable onPress={onBack}>
        <Text style={styles.link}>← Back</Text>
      </Pressable>
      {!ride ? (
        <Text style={styles.muted}>Loading ride…</Text>
      ) : (
        <>
          <View style={styles.card}>
            <Text style={styles.cardTitle}>{ride.route_name || 'Ride'}</Text>
            <Text style={styles.muted}>
              Next stop: {ride.next_stop || '—'} · {ride.latitude.toFixed(4)}, {ride.longitude.toFixed(4)}
            </Text>
            <Text style={ride.available > 0 ? styles.badgeOk : styles.badgeFull}>
              {ride.available > 0 ? `${ride.available} seats available` : 'Full'}
            </Text>
            <Text style={styles.muted}>Route: {routeStops.map((s) => s.name).join(' → ')}</Text>
          </View>

          <RideMap
            stops={routeStops}
            ride={ride}
            selectedStopId={notifyStopId}
            onSelectStop={setNotifyStopId}
          />

          <View style={styles.card}>
            <Text style={styles.cardTitle}>🔔 Alert me before my stop</Text>
            <Text style={styles.label}>Stop</Text>
            <View style={styles.chips}>
              {routeStops.map((s) => (
                <Chip key={s.stop_id} label={s.name} selected={notifyStopId === s.stop_id} onPress={() => setNotifyStopId(s.stop_id)} />
              ))}
            </View>
            <Text style={styles.label}>Stops before to alert</Text>
            <View style={styles.row}>
              <Pressable style={styles.smallBtnGhost} onPress={() => setNotifyCount(Math.max(0, notifyCount - 1))}>
                <Text>−</Text>
              </Pressable>
              <Text style={styles.count}>{notifyCount}</Text>
              <Pressable style={styles.smallBtnGhost} onPress={() => setNotifyCount(notifyCount + 1)}>
                <Text>+</Text>
              </Pressable>
            </View>
            <Pressable
              style={[styles.primaryBtn, !notifyStopId && styles.disabled]}
              disabled={!notifyStopId}
              onPress={() => void act(() => api.setNotify(token, rideId, notifyStopId, notifyCount), 'Alert set!')}
            >
              <Text style={styles.primaryBtnText}>Set alert</Text>
            </Pressable>
            <Pressable
              disabled={!notifyStopId}
              onPress={() => void act(() => api.cancelNotify(token, rideId, notifyStopId), 'Alert cancelled.')}
            >
              <Text style={styles.dangerText}>Cancel alert for this stop</Text>
            </Pressable>
          </View>
        </>
      )}
    </View>
  );
}

function Saved({ token, act }: { token: string; act: ActFn }) {
  const [routes, setRoutes] = useState<SavedRoute[]>([]);
  const [stops, setStops] = useState<SavedStop[]>([]);

  const load = useCallback(async () => {
    const [r, s] = await Promise.all([api.getSavedRoutes(token), api.getSavedStops(token)]);
    setRoutes(r.routes ?? []);
    setStops(s.stops ?? []);
  }, [token]);

  useEffect(() => {
    void load().catch((e: unknown) => void act(() => Promise.reject(e), ''));
  }, [load, act]);

  return (
    <View>
      <Text style={styles.h2}>Saved</Text>
      <Text style={styles.h3}>Routes</Text>
      {routes.length === 0 ? (
        <Text style={styles.muted}>No saved routes yet.</Text>
      ) : (
        routes.map((r) => (
          <View key={r.route_id} style={styles.card}>
            <Text style={styles.cardTitle}>{r.name}</Text>
            <Text style={styles.muted}>
              {r.start} → {r.stop}
            </Text>
            <Pressable
              style={styles.smallBtnGhost}
              onPress={() =>
                void act(async () => {
                  await api.removeRoute(token, r.route_id);
                  await load();
                }, 'Route removed.')
              }
            >
              <Text>Remove</Text>
            </Pressable>
          </View>
        ))
      )}
      <Text style={styles.h3}>Stops</Text>
      {stops.length === 0 ? (
        <Text style={styles.muted}>No saved stops yet.</Text>
      ) : (
        stops.map((s) => (
          <View key={s.stop_id} style={styles.card}>
            <Text style={styles.cardTitle}>{s.name}</Text>
            <Pressable
              style={styles.smallBtnGhost}
              onPress={() =>
                void act(async () => {
                  await api.removeStop(token, s.stop_id);
                  await load();
                }, 'Stop removed.')
              }
            >
              <Text>Remove</Text>
            </Pressable>
          </View>
        ))
      )}
    </View>
  );
}

function Inbox({ token, act }: { token: string; act: ActFn }) {
  const [msgs, setMsgs] = useState<InboxMessage[]>([]);

  const load = useCallback(async () => {
    const r = await api.getInbox(token);
    setMsgs(r.inbox ?? []);
  }, [token]);

  useEffect(() => {
    void load().catch((e: unknown) => void act(() => Promise.reject(e), ''));
  }, [load, act]);

  return (
    <View>
      <Text style={styles.h2}>Inbox</Text>
      {msgs.length === 0 ? (
        <Text style={styles.muted}>No messages yet. Arrival alerts and route/stop change notices land here.</Text>
      ) : (
        msgs.map((m) => (
          <View key={m.msg_id} style={styles.card}>
            <Text>{m.msg}</Text>
            <Text style={styles.muted}>{m.received_at}</Text>
            <Pressable
              style={styles.smallBtnGhost}
              onPress={() =>
                void act(async () => {
                  await api.deleteMsg(token, m.msg_id);
                  await load();
                }, 'Message deleted.')
              }
            >
              <Text>Delete</Text>
            </Pressable>
          </View>
        ))
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1, backgroundColor: '#f3f4f6' },
  center: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  auth: { padding: 24, paddingTop: 80 },
  logo: { fontSize: 34, fontWeight: '800', marginBottom: 8 },
  input: {
    backgroundColor: '#fff', borderWidth: 1, borderColor: '#d1d5db', borderRadius: 10,
    padding: 12, marginBottom: 12, fontSize: 16,
  },
  primaryBtn: { backgroundColor: '#2563eb', borderRadius: 10, padding: 14, alignItems: 'center', marginTop: 4 },
  primaryBtnText: { color: '#fff', fontWeight: '700', fontSize: 16 },
  disabled: { opacity: 0.5 },
  link: { color: '#2563eb', fontSize: 15, marginTop: 6 },
  dangerText: { color: '#dc2626', marginTop: 10 },
  header: {
    flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center',
    backgroundColor: '#111827', paddingHorizontal: 18, paddingTop: 52, paddingBottom: 14,
  },
  headerTitle: { color: '#fff', fontSize: 20, fontWeight: '800' },
  headerLink: { color: '#93c5fd', fontSize: 15 },
  body: { padding: 16, paddingBottom: 32 },
  tabbar: {
    flexDirection: 'row', backgroundColor: '#fff', borderTopWidth: 1, borderTopColor: '#e5e7eb',
    paddingVertical: 10, paddingBottom: 22,
  },
  tab: { flex: 1, alignItems: 'center' },
  tabText: { color: '#6b7280', fontSize: 13, fontWeight: '600' },
  tabTextActive: { color: '#2563eb' },
  h2: { fontSize: 22, fontWeight: '800', marginBottom: 10 },
  h3: { fontSize: 17, fontWeight: '700', marginTop: 18, marginBottom: 8 },
  label: { fontSize: 13, fontWeight: '600', color: '#374151', marginTop: 12, marginBottom: 6 },
  muted: { color: '#6b7280', fontSize: 13, marginBottom: 6 },
  card: {
    backgroundColor: '#fff', borderRadius: 12, padding: 14, marginBottom: 12,
    shadowColor: '#000', shadowOpacity: 0.06, shadowRadius: 4, shadowOffset: { width: 0, height: 1 }, elevation: 2,
  },
  cardTitle: { fontSize: 16, fontWeight: '700', marginBottom: 4 },
  row: { flexDirection: 'row', gap: 8, alignItems: 'center', marginTop: 8, flexWrap: 'wrap' },
  rowBetween: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  smallBtn: { backgroundColor: '#2563eb', borderRadius: 8, paddingVertical: 8, paddingHorizontal: 14 },
  smallBtnText: { color: '#fff', fontWeight: '600' },
  smallBtnGhost: { backgroundColor: '#e5e7eb', borderRadius: 8, paddingVertical: 8, paddingHorizontal: 14, alignSelf: 'flex-start', marginTop: 8 },
  badgeOk: { color: '#166534', backgroundColor: '#dcfce7', alignSelf: 'flex-start', borderRadius: 999, paddingHorizontal: 10, paddingVertical: 2, fontWeight: '700', fontSize: 12, overflow: 'hidden', marginVertical: 4 },
  badgeFull: { color: '#991b1b', backgroundColor: '#fee2e2', alignSelf: 'flex-start', borderRadius: 999, paddingHorizontal: 10, paddingVertical: 2, fontWeight: '700', fontSize: 12, overflow: 'hidden', marginVertical: 4 },
  error: { backgroundColor: '#fee2e2', color: '#991b1b', borderRadius: 8, padding: 10, marginBottom: 12 },
  notice: { backgroundColor: '#dcfce7', color: '#166534', borderRadius: 8, padding: 10, marginBottom: 12 },
  chips: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginBottom: 6 },
  chip: { backgroundColor: '#e5e7eb', borderRadius: 999, paddingVertical: 7, paddingHorizontal: 13 },
  chipSelected: { backgroundColor: '#2563eb' },
  chipTextSelected: { color: '#fff', fontWeight: '700' },
  count: { fontSize: 18, fontWeight: '700', minWidth: 28, textAlign: 'center' },
});
