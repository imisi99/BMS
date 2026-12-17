import { useCallback, useEffect, useState } from 'react';
import { api, decodeToken } from './api';
import MapView from './components/MapView';
import type {
  BusView,
  InboxMessage,
  RideView,
  RouteView,
  SavedRoute,
  SavedStop,
  StopView,
} from './types';

type Screen = 'catalog' | 'search' | 'saved' | 'inbox' | 'admin';
const TOKEN_KEY = 'bms_token';

function errMsg(e: unknown): string {
  return e instanceof Error ? e.message : 'Something went wrong';
}

export default function App() {
  const [token, setToken] = useState<string>(() => localStorage.getItem(TOKEN_KEY) ?? '');

  const handleToken = (t: string) => {
    localStorage.setItem(TOKEN_KEY, t);
    setToken(t);
  };
  const logout = () => {
    localStorage.removeItem(TOKEN_KEY);
    setToken('');
  };

  if (!token) {
    return <AuthPage onToken={handleToken} />;
  }
  return <Shell token={token} onLogout={logout} />;
}

function AuthPage({ onToken }: { onToken: (t: string) => void }) {
  const [mode, setMode] = useState<'login' | 'signup' | 'forgot'>('login');
  const [fullname, setFullname] = useState('');
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  // Forgot-password steps: 0 = enter email, 1 = enter code + new password.
  const [forgotStep, setForgotStep] = useState(0);
  const [otp, setOtp] = useState('');
  const [newPassword, setNewPassword] = useState('');

  const submit = async (ev: React.FormEvent) => {
    ev.preventDefault();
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
          ? await api.login(username, password)
          : await api.signup(fullname, username, email, password);
      onToken(res.token);
    } catch (e) {
      setError(errMsg(e));
    }
  };

  return (
    <div className="auth-wrap">
      <form className="card auth-card" onSubmit={submit}>
        <h2 style={{ marginTop: 0 }}>🚌 BMS</h2>
        <p className="muted">Bus Management System — find your ride, track it live.</p>
        {error && <div className="error">{error}</div>}
        {notice && <div className="ok">{notice}</div>}

        {mode === 'forgot' ? (
          <>
            {forgotStep === 0 ? (
              <div className="field">
                <label>Account email</label>
                <input
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="you@example.com"
                  required
                />
              </div>
            ) : (
              <>
                <p className="muted">
                  Enter the 6-digit code sent to <strong>{email}</strong> and choose a new password
                  (at least 8 characters).
                </p>
                <div className="field">
                  <label>Reset code</label>
                  <input
                    value={otp}
                    onChange={(e) => setOtp(e.target.value)}
                    placeholder="123456"
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    required
                  />
                </div>
                <div className="field">
                  <label>New password</label>
                  <input
                    type="password"
                    value={newPassword}
                    onChange={(e) => setNewPassword(e.target.value)}
                    required
                  />
                </div>
              </>
            )}
            <button type="submit" style={{ width: '100%' }}>
              {forgotStep === 0 ? 'Send reset code' : 'Reset password'}
            </button>
            <div className="row">
              <button
                type="button"
                className="secondary"
                onClick={() => {
                  setMode('login');
                  setForgotStep(0);
                  setError('');
                  setNotice('');
                }}
              >
                Back to log in
              </button>
            </div>
          </>
        ) : (
          <>
            {mode === 'signup' && (
              <>
                <div className="field">
                  <label>Full name</label>
                  <input value={fullname} onChange={(e) => setFullname(e.target.value)} required />
                </div>
                <div className="field">
                  <label>Email</label>
                  <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
                </div>
              </>
            )}
            <div className="field">
              <label>Username{mode === 'login' ? ' or email' : ''}</label>
              <input value={username} onChange={(e) => setUsername(e.target.value)} required />
            </div>
            <div className="field">
              <label>Password</label>
              <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
            </div>
            <button type="submit" style={{ width: '100%' }}>
              {mode === 'login' ? 'Log in' : 'Sign up'}
            </button>
            <div className="row">
              <span className="muted">{mode === 'login' ? 'No account?' : 'Already registered?'}</span>
              <button
                type="button"
                className="secondary"
                onClick={() => {
                  setMode(mode === 'login' ? 'signup' : 'login');
                  setError('');
                  setNotice('');
                }}
              >
                {mode === 'login' ? 'Create account' : 'Log in'}
              </button>
              {mode === 'login' && (
                <button
                  type="button"
                  className="secondary"
                  onClick={() => {
                    setMode('forgot');
                    setForgotStep(0);
                    setError('');
                    setNotice('');
                  }}
                >
                  Forgot password?
                </button>
              )}
            </div>
          </>
        )}
      </form>
    </div>
  );
}

function Shell({ token, onLogout }: { token: string; onLogout: () => void }) {
  const me = decodeToken(token);
  const [screen, setScreen] = useState<Screen>('catalog');
  const [stops, setStops] = useState<StopView[]>([]);
  const [routes, setRoutes] = useState<RouteView[]>([]);
  const [rides, setRides] = useState<RideView[]>([]);
  const [buses, setBuses] = useState<BusView[]>([]);
  const [selectedRideId, setSelectedRideId] = useState<string | null>(null);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  const loadCatalog = useCallback(async () => {
    try {
      const [s, r, rd, b] = await Promise.all([
        api.listStops(token),
        api.listRoutes(token),
        api.listRides(token),
        api.listBuses(token),
      ]);
      setStops(s.stops ?? []);
      setRoutes(r.routes ?? []);
      setRides(rd.rides ?? []);
      setBuses(b.buses ?? []);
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
      setNotice(success);
    } catch (e) {
      setError(errMsg(e));
    }
  };

  const tabs: { id: Screen; label: string }[] = [
    { id: 'catalog', label: 'Catalogue' },
    { id: 'search', label: 'Find a ride' },
    { id: 'saved', label: 'Saved' },
    { id: 'inbox', label: 'Inbox' },
    ...(me.admin ? [{ id: 'admin' as Screen, label: 'Admin' }] : []),
  ];

  return (
    <div>
      <header className="topbar">
        <div className="brand">🚌 BMS</div>
        <nav>
          {tabs.map((t) => (
            <button
              key={t.id}
              className={screen === t.id && !selectedRideId ? 'active' : ''}
              onClick={() => {
                setScreen(t.id);
                setSelectedRideId(null);
              }}
            >
              {t.label}
            </button>
          ))}
        </nav>
        <button className="secondary" onClick={onLogout}>
          Log out
        </button>
      </header>

      <main className="container">
        {error && <div className="error">{error}</div>}
        {notice && <div className="ok">{notice}</div>}

        {selectedRideId ? (
          <RideDetail token={token} rideId={selectedRideId} onBack={() => setSelectedRideId(null)} act={act} />
        ) : screen === 'catalog' ? (
          <Catalog
            token={token}
            stops={stops}
            routes={routes}
            rides={rides}
            onViewRide={setSelectedRideId}
            act={act}
            reload={loadCatalog}
          />
        ) : screen === 'search' ? (
          <Search
            token={token}
            stops={stops}
            routes={routes}
            onViewRide={setSelectedRideId}
            act={act}
          />
        ) : screen === 'saved' ? (
          <Saved token={token} act={act} />
        ) : screen === 'inbox' ? (
          <Inbox token={token} act={act} />
        ) : (
          <AdminPanel
            token={token}
            stops={stops}
            routes={routes}
            rides={rides}
            buses={buses}
            act={act}
            reload={loadCatalog}
          />
        )}
      </main>
    </div>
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
    <div className="card" style={{ marginBottom: 0 }}>
      <h3>{ride.route_name || 'Ride'}</h3>
      <div className="muted">
        Next stop: <strong>{ride.next_stop || '—'}</strong>
        <br />
        Position: {ride.latitude.toFixed(4)}, {ride.longitude.toFixed(4)}
      </div>
      <div className="row">
        <span className={ride.available > 0 ? 'badge' : 'badge full'}>
          {ride.available > 0 ? `${ride.available} seats available` : 'Full'}
        </span>
        <button onClick={() => onView(ride.ride_id)}>View live</button>
        {onSaveRoute && (
          <button className="secondary" onClick={() => onSaveRoute(ride.route_id)}>
            Save route
          </button>
        )}
      </div>
    </div>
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
  const saveStop = async (id: string) => {
    await act(() => api.saveStop(token, id), 'Stop saved.');
  };
  const saveRoute = async (id: string) => {
    await act(() => api.saveRoute(token, id), 'Route saved.');
  };

  return (
    <div>
      <div className="row" style={{ margin: '0 0 12px' }}>
        <h2 style={{ margin: 0 }}>Catalogue</h2>
        <button className="secondary" onClick={() => void reload()}>
          Refresh
        </button>
      </div>

      <h3>🚌 Rides available now</h3>
      {rides.length === 0 ? (
        <p className="muted">No rides yet — an admin needs to create one.</p>
      ) : (
        <div className="grid" style={{ marginBottom: 24 }}>
          {rides.map((r) => (
            <RideCard key={r.ride_id} ride={r} onView={onViewRide} onSaveRoute={saveRoute} />
          ))}
        </div>
      )}

      <h3>🛣️ Routes</h3>
      {routes.length === 0 ? (
        <p className="muted">No routes yet.</p>
      ) : (
        <div className="grid" style={{ marginBottom: 24 }}>
          {routes.map((route) => (
            <div className="card" key={route.route_id} style={{ marginBottom: 0 }}>
              <h3>{route.name}</h3>
              <div className="muted">
                {route.stops.map((s) => s.name).join(' → ') || 'No stops'}
              </div>
              <div className="row">
                <button className="secondary" onClick={() => void saveRoute(route.route_id)}>
                  Save route
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      <h3>🚏 Stops</h3>
      {stops.length === 0 ? (
        <p className="muted">No stops yet.</p>
      ) : (
        <div className="grid">
          {stops.map((stop) => (
            <div className="card" key={stop.id} style={{ marginBottom: 0 }}>
              <h3>{stop.name}</h3>
              <div className="muted">
                {stop.latitude.toFixed(4)}, {stop.longitude.toFixed(4)}
              </div>
              <div className="row">
                <button className="secondary" onClick={() => void saveStop(stop.id)}>
                  Save stop
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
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

  const run = async (ev: React.FormEvent) => {
    ev.preventDefault();
    setResults(null);
    await act(async () => {
      const res =
        mode === 'route' ? await api.findByRoute(token, routeId) : await api.findByStops(token, startId, stopId);
      setResults(res.rides ?? []);
    }, 'Search complete.');
  };

  return (
    <div>
      <h2>Find a ride</h2>
      <div className="row" style={{ marginBottom: 12 }}>
        <button className={mode === 'stops' ? '' : 'secondary'} onClick={() => setMode('stops')}>
          By start → destination
        </button>
        <button className={mode === 'route' ? '' : 'secondary'} onClick={() => setMode('route')}>
          By route
        </button>
      </div>
      <form className="card" onSubmit={run}>
        {mode === 'route' ? (
          <div className="field">
            <label>Route</label>
            <select value={routeId} onChange={(e) => setRouteId(e.target.value)} required>
              <option value="">Select a route…</option>
              {routes.map((r) => (
                <option key={r.route_id} value={r.route_id}>
                  {r.name}
                </option>
              ))}
            </select>
          </div>
        ) : (
          <div className="two-col">
            <div className="field">
              <label>From stop</label>
              <select value={startId} onChange={(e) => setStartId(e.target.value)} required>
                <option value="">Select…</option>
                {stops.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>To stop</label>
              <select value={stopId} onChange={(e) => setStopId(e.target.value)} required>
                <option value="">Select…</option>
                {stops.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>
            </div>
          </div>
        )}
        <button type="submit">Search rides</button>
      </form>

      {results !== null && (
        <>
          <h3>Results ({results.length})</h3>
          {results.length === 0 ? (
            <p className="muted">No rides match that journey right now.</p>
          ) : (
            <div className="grid">
              {results.map((r) => (
                <RideCard key={r.ride_id} ride={r} onView={onViewRide} />
              ))}
            </div>
          )}
        </>
      )}
    </div>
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
  const [route, setRoute] = useState<RouteView | null>(null);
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
          if (!cancelled) setRoute(route);
        }
      } catch {
        /* polling errors surface via the shells error banner on actions */
      }
    };
    void load(true);
    const id = setInterval(() => void load(false), 5000);
    return () => {
      cancelled = true;
      clearInterval(id);
    };
  }, [token, rideId]);

  const mapStops =
    route?.stops.map((s) => ({
      lat: s.latitude,
      lng: s.longitude,
      label: `${s.position}. ${s.name}`,
      isNext: ride?.next_stop_id === s.stop_id,
    })) ?? [];

  return (
    <div>
      <button className="secondary" onClick={onBack} style={{ marginBottom: 12 }}>
        ← Back
      </button>
      {!ride ? (
        <p className="muted">Loading ride…</p>
      ) : (
        <>
          <div className="card">
            <h2 style={{ marginTop: 0 }}>{ride.route_name || 'Ride'}</h2>
            <div className="muted">
              Next stop: <strong>{ride.next_stop || '—'}</strong> · Position: {ride.latitude.toFixed(4)},{' '}
              {ride.longitude.toFixed(4)} · Updated live every 5s
            </div>
            <div className="row">
              <span className={ride.available > 0 ? 'badge' : 'badge full'}>
                {ride.available > 0 ? `${ride.available} seats available` : 'Full'}
              </span>
            </div>
          </div>

          <MapView
            stops={mapStops}
            ridePosition={
              ride.latitude !== 0 || ride.longitude !== 0
                ? { lat: ride.latitude, lng: ride.longitude }
                : null
            }
            busLabel={`${ride.route_name || 'Bus'} • Next: ${ride.next_stop || '—'} • ${ride.available} seats free`}
          />

          <form
            className="card"
            style={{ marginTop: 14 }}
            onSubmit={(ev) => {
              ev.preventDefault();
              void act(
                () => api.setNotify(token, rideId, notifyStopId, notifyCount),
                'Alert set — we will message your inbox as the bus approaches.',
              );
            }}
          >
            <h3>🔔 Alert me before my stop</h3>
            <div className="two-col">
              <div className="field">
                <label>Stop</label>
                <select value={notifyStopId} onChange={(e) => setNotifyStopId(e.target.value)} required>
                  <option value="">Select a stop…</option>
                  {(route?.stops ?? []).map((s) => (
                    <option key={s.stop_id} value={s.stop_id}>
                      {s.name}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Alert me (stops before)</label>
                <input
                  type="number"
                  min={0}
                  value={notifyCount}
                  onChange={(e) => setNotifyCount(Number(e.target.value))}
                  required
                />
              </div>
            </div>
            <div className="row">
              <button type="submit">Set alert</button>
              <button
                type="button"
                className="danger"
                disabled={!notifyStopId}
                onClick={() =>
                  void act(() => api.cancelNotify(token, rideId, notifyStopId), 'Alert cancelled.')
                }
              >
                Cancel alert for this stop
              </button>
            </div>
          </form>
        </>
      )}
    </div>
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
    <div>
      <h2>Saved</h2>
      <h3>Routes</h3>
      {routes.length === 0 ? (
        <p className="muted">No saved routes yet — save one from the catalogue.</p>
      ) : (
        <div className="grid" style={{ marginBottom: 24 }}>
          {routes.map((r) => (
            <div className="card" key={r.route_id} style={{ marginBottom: 0 }}>
              <h3>{r.name}</h3>
              <div className="muted">
                {r.start} → {r.stop}
              </div>
              <div className="row">
                <button
                  className="danger"
                  onClick={() =>
                    void act(async () => {
                      await api.removeRoute(token, r.route_id);
                      await load();
                    }, 'Route removed.')
                  }
                >
                  Remove
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
      <h3>Stops</h3>
      {stops.length === 0 ? (
        <p className="muted">No saved stops yet.</p>
      ) : (
        <div className="grid">
          {stops.map((s) => (
            <div className="card" key={s.stop_id} style={{ marginBottom: 0 }}>
              <h3>{s.name}</h3>
              <div className="row">
                <button
                  className="danger"
                  onClick={() =>
                    void act(async () => {
                      await api.removeStop(token, s.stop_id);
                      await load();
                    }, 'Stop removed.')
                  }
                >
                  Remove
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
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
    <div>
      <h2>Inbox</h2>
      {msgs.length === 0 ? (
        <p className="muted">No messages yet. Arrival alerts and route/stop change notices land here.</p>
      ) : (
        msgs.map((m) => (
          <div className="card" key={m.msg_id}>
            <div>{m.msg}</div>
            <div className="muted">{m.received_at ? new Date(m.received_at).toLocaleString() : ''}</div>
            <div className="row">
              <button
                className="danger"
                onClick={() =>
                  void act(async () => {
                    await api.deleteMsg(token, m.msg_id);
                    await load();
                  }, 'Message deleted.')
                }
              >
                Delete
              </button>
            </div>
          </div>
        ))
      )}
    </div>
  );
}

function AdminPanel({
  token,
  stops,
  routes,
  rides,
  buses,
  act,
  reload,
}: {
  token: string;
  stops: StopView[];
  routes: RouteView[];
  rides: RideView[];
  buses: BusView[];
  act: ActFn;
  reload: () => Promise<void>;
}) {
  const [stopName, setStopName] = useState('');
  const [stopLat, setStopLat] = useState('6.45');
  const [stopLong, setStopLong] = useState('3.40');

  const [busCap, setBusCap] = useState('40');
  const [busLicense, setBusLicense] = useState('');

  const [routeName, setRouteName] = useState('');
  const [routeStops, setRouteStops] = useState<string[]>([]);

  const [rideBus, setRideBus] = useState('');
  const [rideRoute, setRideRoute] = useState('');

  const [admName, setAdmName] = useState('');
  const [admUsername, setAdmUsername] = useState('');
  const [admEmail, setAdmEmail] = useState('');
  const [admPassword, setAdmPassword] = useState('');
  const [deleteAdminId, setDeleteAdminId] = useState('');

  const [updRide, setUpdRide] = useState('');
  const [updCap, setUpdCap] = useState('0');
  const [updLat, setUpdLat] = useState('6.45');
  const [updLong, setUpdLong] = useState('3.40');
  const [updNext, setUpdNext] = useState('');

  const toggleStop = (id: string) =>
    setRouteStops((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

  const done = async (fn: () => Promise<unknown>, msg: string) => {
    await act(fn, msg);
    await reload();
  };

  return (
    <div>
      <h2>Admin</h2>

      <form
        className="card"
        onSubmit={(ev) => {
          ev.preventDefault();
          void done(
            () => api.createAdmin(token, admName, admUsername, admEmail, admPassword),
            'Admin created.',
          );
        }}
      >
        <h3>Create another admin</h3>
        <div className="two-col">
          <div className="field">
            <label>Full name</label>
            <input value={admName} onChange={(e) => setAdmName(e.target.value)} required />
          </div>
          <div className="field">
            <label>Username</label>
            <input value={admUsername} onChange={(e) => setAdmUsername(e.target.value)} required />
          </div>
          <div className="field">
            <label>Email</label>
            <input type="email" value={admEmail} onChange={(e) => setAdmEmail(e.target.value)} required />
          </div>
          <div className="field">
            <label>Password (8+ characters)</label>
            <input type="password" value={admPassword} onChange={(e) => setAdmPassword(e.target.value)} required />
          </div>
        </div>
        <button type="submit">Create admin</button>
      </form>

      <form
        className="card"
        onSubmit={(ev) => {
          ev.preventDefault();
          void done(() => api.deleteAdmin(token, deleteAdminId), 'Admin deleted.');
        }}
      >
        <h3>Delete an admin</h3>
        <p className="muted">Enter the target admin's user ID. You cannot delete your own account or the last remaining admin.</p>
        <div className="field">
          <label>Admin user ID</label>
          <input value={deleteAdminId} onChange={(e) => setDeleteAdminId(e.target.value)} required />
        </div>
        <button type="submit" className="danger">
          Delete admin
        </button>
      </form>

      <form
        className="card"
        onSubmit={(ev) => {
          ev.preventDefault();
          void done(
            () => api.createStop(token, stopName, Number(stopLong), Number(stopLat)),
            'Stop created.',
          );
        }}
      >
        <h3>Create stop</h3>
        <div className="two-col">
          <div className="field">
            <label>Name</label>
            <input value={stopName} onChange={(e) => setStopName(e.target.value)} required />
          </div>
          <div className="two-col">
            <div className="field">
              <label>Latitude</label>
              <input type="number" step="any" value={stopLat} onChange={(e) => setStopLat(e.target.value)} required />
            </div>
            <div className="field">
              <label>Longitude</label>
              <input type="number" step="any" value={stopLong} onChange={(e) => setStopLong(e.target.value)} required />
            </div>
          </div>
        </div>
        <button type="submit">Create stop</button>
      </form>

      <form
        className="card"
        onSubmit={(ev) => {
          ev.preventDefault();
          void done(() => api.createBus(token, Number(busCap), busLicense), 'Bus created.');
        }}
      >
        <h3>Create bus</h3>
        <div className="two-col">
          <div className="field">
            <label>Capacity</label>
            <input type="number" min={1} value={busCap} onChange={(e) => setBusCap(e.target.value)} required />
          </div>
          <div className="field">
            <label>License plate</label>
            <input value={busLicense} onChange={(e) => setBusLicense(e.target.value)} required />
          </div>
        </div>
        <button type="submit">Create bus</button>
        {buses.length > 0 && (
          <div style={{ marginTop: 12 }}>
            {buses.map((b) => (
              <div className="row" key={b.id} style={{ marginTop: 4 }}>
                <span>
                  {b.license} · {b.capacity} seats
                </span>
                <button
                  type="button"
                  className="danger"
                  onClick={() => void done(() => api.deleteBus(token, b.id), 'Bus deleted.')}
                >
                  Delete
                </button>
              </div>
            ))}
          </div>
        )}
      </form>

      <form
        className="card"
        onSubmit={(ev) => {
          ev.preventDefault();
          void done(() => api.createRoute(token, routeName, routeStops), 'Route created.');
        }}
      >
        <h3>Create route</h3>
        <div className="field">
          <label>Name</label>
          <input value={routeName} onChange={(e) => setRouteName(e.target.value)} required />
        </div>
        <div className="field">
          <label>Stops (tick in route order)</label>
          {stops.length === 0 ? (
            <p className="muted">Create some stops first.</p>
          ) : (
            stops.map((s) => (
              <label key={s.id} style={{ display: 'flex', gap: 8, alignItems: 'center', fontWeight: 400 }}>
                <input
                  type="checkbox"
                  style={{ width: 'auto' }}
                  checked={routeStops.includes(s.id)}
                  onChange={() => toggleStop(s.id)}
                />
                {s.name}
                {routeStops.includes(s.id) && <span className="badge">#{routeStops.indexOf(s.id) + 1}</span>}
              </label>
            ))
          )}
        </div>
        <button type="submit" disabled={routeStops.length === 0}>
          Create route
        </button>
      </form>

      <form
        className="card"
        onSubmit={(ev) => {
          ev.preventDefault();
          void done(() => api.createRide(token, rideBus, rideRoute), 'Ride created.');
        }}
      >
        <h3>Create ride</h3>
        <div className="two-col">
          <div className="field">
            <label>Bus</label>
            <select value={rideBus} onChange={(e) => setRideBus(e.target.value)} required>
              <option value="">Select a bus…</option>
              {buses.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.license} ({b.capacity} seats)
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label>Route</label>
            <select value={rideRoute} onChange={(e) => setRideRoute(e.target.value)} required>
              <option value="">Select a route…</option>
              {routes.map((r) => (
                <option key={r.route_id} value={r.route_id}>
                  {r.name}
                </option>
              ))}
            </select>
          </div>
        </div>
        <button type="submit">Create ride</button>
      </form>

      <form
        className="card"
        onSubmit={(ev) => {
          ev.preventDefault();
          const payload: { capacity: number; longitude: number; latitude: number; nextstopid?: string } = {
            capacity: Number(updCap),
            longitude: Number(updLong),
            latitude: Number(updLat),
          };
          if (updNext) payload.nextstopid = updNext;
          void done(() => api.updateRide(token, updRide, payload), 'Ride updated (passengers subscribed to alerts will be notified).');
        }}
      >
        <h3>Update a ride (driver telemetry)</h3>
        <div className="field">
          <label>Ride</label>
          <select value={updRide} onChange={(e) => setUpdRide(e.target.value)} required>
            <option value="">Select a ride…</option>
            {rides.map((r) => (
              <option key={r.ride_id} value={r.ride_id}>
                {r.route_name} — next: {r.next_stop || '—'}
              </option>
            ))}
          </select>
        </div>
        <div className="two-col">
          <div className="field">
            <label>Occupancy (passengers on board)</label>
            <input type="number" min={0} value={updCap} onChange={(e) => setUpdCap(e.target.value)} required />
          </div>
          <div className="field">
            <label>Next stop (optional)</label>
            <select value={updNext} onChange={(e) => setUpdNext(e.target.value)}>
              <option value="">Unchanged</option>
              {stops.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label>Latitude</label>
            <input type="number" step="any" value={updLat} onChange={(e) => setUpdLat(e.target.value)} required />
          </div>
          <div className="field">
            <label>Longitude</label>
            <input type="number" step="any" value={updLong} onChange={(e) => setUpdLong(e.target.value)} required />
          </div>
        </div>
        <button type="submit">Update ride</button>
      </form>
    </div>
  );
}
