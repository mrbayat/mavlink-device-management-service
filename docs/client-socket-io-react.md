# اتصال کلاینت React به Socket.IO (Management)

این سند برای تیم فرانت (React) است. هدف: بعد از login موفق، به سوکت Management وصل شوید، `heartbeat` بزنید، و وضعیت `online` اپراتور درست بماند.

برای handoff کوتاه فقط دربارهٔ event `config`، ببینید: [`client-socket-config.md`](./client-socket-config.md).

برای handoff کوتاه logout و قطع سوکت، ببینید: [`client-socket-logout.md`](./client-socket-logout.md).

برای handoff وصل/قطع device (`device_connection`)، ببینید: [`client-socket-device-connection.md`](./client-socket-device-connection.md).

---

## خلاصهٔ سریع

| مورد | مقدار |
|------|--------|
| پروتکل | Socket.IO v4 client ↔ سرور Socket.IO (Engine.IO) |
| Path | `/socket.io` (ثابت) |
| Auth | Cookie دسترسی `management_access` روی handshake |
| نقش مجاز | فقط `ADMIN` و `SUPERADMIN` |
| Event سرور→کلاینت بعد از connect | `config` |
| Payloadی `config` | `{ "heartbeat_interval_ms": 25000 }` |
| Event کلاینت→سرور | `heartbeat` |
| Ack سرور | `{ "ok": true, "server_time": "<RFC3339 UTC>" }` |
| بازهٔ heartbeat | از `config.heartbeat_interval_ms` بخوانید (پیش‌فرض سرور **۲۵۰۰۰** ms) |
| Event سرور→کلاینت هنگام پایان session | `session_ended` |
| Payloadی `session_ended` | `{ "reason": "logout" \| "password_changed" }` |
| بعد از logout / change-password | سرور سوکت را force-disconnect می‌کند؛ کلاینت هم باید `disconnect` بزند |
| Room خودکار device | `device_presence` |
| Event سرور→کلاینت وصل/قطع device | `device_connection` |
| Payloadی `device_connection` | `{ "device_type", "status", "id", "device_info" }` |

---

## پیش‌نیاز

1. کاربر با HTTP لاگین کرده باشد:
   - `POST /api/management/v1/auth/login`
   - مرورگر cookieی `management_access` را ذخیره کند (`Path=/`).
2. درخواست‌های بعدی API و سوکت باید cookie را بفرستند (`credentials: 'include'` برای fetch، و `withCredentials: true` برای Socket.IO در مرورگر).
3. اگر فرانت روی origin دیگری است (مثلاً Vite روی `:5173` و API روی `:8080`)، یا:
   - از **proxy** توسعه استفاده کنید تا same-origin شود، یا
   - reverse-proxy در محیط واقعی هر دو را زیر یک دامنه بگذارید.

بدون cookie معتبر، handshake با خطای `unauthorized` رد می‌شود.

---

## نصب

```bash
npm install socket.io-client
```

نسخهٔ پیشنهادی کلاینت: `socket.io-client` **v4**.

---

## اتصال در React (الگوی پیشنهادی)

### ۱) ساخت کلاینت بعد از login

```ts
import { io, Socket } from 'socket.io-client';

const SOCKET_PATH = '/socket.io';
const DEFAULT_HEARTBEAT_MS = 25_000;

export function createManagementSocket(baseURL: string): Socket {
  // baseURL مثلاً '' (same-origin) یا 'https://management.example.com'
  return io(baseURL, {
    path: SOCKET_PATH,
    transports: ['websocket', 'polling'],
    withCredentials: true, // الزامی: cookie management_access روی handshake
    reconnection: true,
    reconnectionAttempts: 10,
    reconnectionDelay: 1000,
    timeout: 10_000,
    autoConnect: false, // خودتان بعد از login وصل کنید
  });
}
```

### ۲) Hook ساده

```tsx
import { useEffect, useRef, useState } from 'react';
import type { Socket } from 'socket.io-client';
import { createManagementSocket } from './createManagementSocket';

type HeartbeatAck = {
  ok: boolean;
  server_time: string; // مثلاً 2026-11-16T08:00:00Z
};

type SocketClientConfig = {
  heartbeat_interval_ms: number;
};

export function useManagementSocket(enabled: boolean, baseURL = '') {
  const socketRef = useRef<Socket | null>(null);
  const [connected, setConnected] = useState(false);
  const [lastServerTime, setLastServerTime] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!enabled) return;

    const socket = createManagementSocket(baseURL);
    socketRef.current = socket;
    let timer: number | undefined;

    const sendHeartbeat = () => {
      if (!socket.connected) return;
      socket.timeout(5000).emit('heartbeat', (err: Error | null, ack?: HeartbeatAck) => {
        if (err) {
          setError(err.message);
          return;
        }
        if (ack?.ok && ack.server_time) {
          setLastServerTime(ack.server_time);
        }
      });
    };

    const startHeartbeatLoop = (intervalMs: number) => {
      if (timer !== undefined) window.clearInterval(timer);
      sendHeartbeat(); // یک‌بار فوری
      timer = window.setInterval(sendHeartbeat, intervalMs);
    };

    const onConnect = () => {
      setConnected(true);
      setError(null);
      // اگر config دیر رسید، موقتاً با پیش‌فرض شروع کنید؛ با event config اصلاح می‌شود
      startHeartbeatLoop(DEFAULT_HEARTBEAT_MS);
    };
    const onConfig = (cfg: SocketClientConfig) => {
      const ms = Number(cfg?.heartbeat_interval_ms);
      startHeartbeatLoop(Number.isFinite(ms) && ms > 0 ? ms : DEFAULT_HEARTBEAT_MS);
    };
    const stopHeartbeat = () => {
      if (timer !== undefined) {
        window.clearInterval(timer);
        timer = undefined;
      }
    };

    const teardown = () => {
      stopHeartbeat();
      setConnected(false);
    };

    const onDisconnect = () => teardown();
    const onSessionEnded = (_payload: { reason?: string }) => {
      // سرور قبل از force-disconnect این را می‌فرستد (logout / change-password)
      teardown();
    };
    const onConnectError = (err: Error) => {
      setConnected(false);
      // سرور معمولاً "unauthorized" یا "forbidden" می‌فرستد
      setError(err.message || 'connect_error');
    };

    socket.on('connect', onConnect);
    socket.on('config', onConfig);
    socket.on('session_ended', onSessionEnded);
    socket.on('disconnect', onDisconnect);
    socket.on('connect_error', onConnectError);

    socket.connect();

    return () => {
      stopHeartbeat();
      socket.off('connect', onConnect);
      socket.off('config', onConfig);
      socket.off('session_ended', onSessionEnded);
      socket.off('disconnect', onDisconnect);
      socket.off('connect_error', onConnectError);
      socket.disconnect();
      socketRef.current = null;
    };
  }, [enabled, baseURL]);

  return { connected, lastServerTime, error, socket: socketRef };
}
```

### ۳) استفاده در صفحه

```tsx
function AppShell({ isLoggedIn }: { isLoggedIn: boolean }) {
  const { connected, lastServerTime, error } = useManagementSocket(isLoggedIn);

  return (
    <div>
      <span>Socket: {connected ? 'online' : 'offline'}</span>
      {lastServerTime && <span> server_time={lastServerTime}</span>}
      {error && <span> error={error}</span>}
    </div>
  );
}
```

---

## Logout و قطع سوکت

بعد از `POST /api/management/v1/auth/logout` موفق:

1. Cookieها از سمت سرور پاک می‌شوند.
2. سرور به سوکت‌های همان session رویداد `session_ended` با `{ "reason": "logout" }` می‌فرستد و connection را force-disconnect می‌کند.
3. کلاینت باید فوراً cleanup کند: stop heartbeat، `socket.disconnect()`، و ref را `null` کنید.
4. `useManagementSocket(false)` (غیرفعال کردن hook با `isLoggedIn=false`) همین cleanup را انجام می‌دهد.

نمونهٔ جریان logout:

```ts
async function logout(socket: Socket | null) {
  await fetch('/api/management/v1/auth/logout', {
    method: 'POST',
    credentials: 'include',
  });
  // حتی اگر سرور خودش قطع کند، کلاینت هم disconnect بزند
  socket?.disconnect();
  // سپس state لاگین را false کنید تا hook سوکت را mount نکند
}
```

برای `change-password` موفق هم سرور `session_ended` با `reason: "password_changed"` می‌فرستد و **همه** سوکت‌های آن کاربر را قطع می‌کند؛ کلاینت باید دوباره login کند.

---

## Vite proxy (توصیه‌شده در local)

اگر API روی `http://127.0.0.1:8080` است و React روی `5173`:

```ts
// vite.config.ts
export default defineConfig({
  server: {
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
      '/socket.io': {
        target: 'http://127.0.0.1:8080',
        ws: true,
        changeOrigin: true,
      },
    },
  },
});
```

بعد در کلاینت:

```ts
createManagementSocket(''); // same-origin از طریق proxy
```

لاگین هم باید به `/api/...` relative بزنید تا cookie روی همان host ست شود.

---

## قرارداد `config` (بلافاصله بعد از connect)

سرور بعد از handshake موفق یک‌بار event زیر را می‌فرستد:

```text
event: config
```

```json
{
  "heartbeat_interval_ms": 25000
}
```

کلاینت باید interval تایمر `heartbeat` را از همین فیلد بگیرد (نه hard-code ثابت، مگر به‌عنوان fallback).

## قرارداد heartbeat

### کلاینت → سرور

```text
event: heartbeat
payload: (اختیاری؛ فعلاً لازم نیست)
ack callback: الزامی برای دریافت پاسخ
```

### سرور → کلاینت (ack موفق)

```json
{
  "ok": true,
  "server_time": "2026-11-16T08:00:00Z"
}
```

- `server_time` همیشه UTC با پسوند `Z` است (RFC3339).
- اگر Principal روی سوکت نباشد، ack موفق `ok:true` داده نمی‌شود.
- قطع به‌خاطر miss شدن heartbeat فعلاً از سمت سرور انجام نمی‌شود؛ ولی برای زنده نگه داشتن presence و TTL باید heartbeat را بفرستید.

---

## Presence اپراتور (رفتار سمت سرور)

این حضور مخصوص **کاربر Management** است (نه DM Link / GCS).

| رویداد | اثر |
|--------|------|
| اولین سوکت authenticated وصل شود | `online=true` و `last_activity_at` به‌روز می‌شود |
| چند تب / چند اتصال | با شمارنده؛ بستن یک تب اشتباه offline نمی‌کند |
| آخرین سوکت قطع شود | `online=false` و `last_activity_at` به‌روز می‌شود |
| heartbeat | TTL زنده می‌ماند؛ نوشتن `last_activity_at` throttle می‌شود |

خواندن وضعیت از REST:

```http
GET /api/management/v1/users
```

نمونهٔ آیتم:

```json
{
  "id": "...",
  "username": "ada",
  "fullname": "Ada",
  "role": "ADMIN",
  "status": "ACTIVE",
  "created_at": "2026-01-02T03:04:05Z",
  "online": true,
  "last_activity_at": "2026-11-16T08:00:00Z"
}
```

فیلتر اختیاری: `?online=true` یا `?online=false`.

> Broadcast سوکت شبیه `user.presence` فعلاً وجود ندارد؛ برای UI لیست کاربران از REST استفاده کنید (و در صورت نیاز polling سبک).

---

## خطاهای رایج handshake

| پیام `connect_error` | معنی | کار کلاینت |
|----------------------|------|------------|
| `unauthorized` | cookie نیست / منقضی / نامعتبر | دوباره login / refresh |
| `forbidden` | نقش مجاز نیست | کاربر نباید به سوکت وصل شود |

نمونه:

```ts
socket.on('connect_error', (err) => {
  if (/unauthorized/i.test(err.message)) {
    // مثلاً refresh token یا هدایت به صفحه login
  }
});
```

---

## چک‌لیست اتصال موفق

1. Login HTTP → cookie `management_access` ست شده.
2. `io(url, { path: '/socket.io', withCredentials: true })`.
3. Event `connect` آمده.
4. Event `config` با `heartbeat_interval_ms` آمده.
5. طبق همان interval: `socket.timeout(5000).emit('heartbeat', cb)` و `ack.ok === true`.
6. در List کاربران، همان کاربر `online: true` می‌شود.
7. بستن همهٔ تب‌ها → بعد از disconnect، `online: false`.
8. `POST /logout` → event `session_ended` (reason=`logout`) و/یا `disconnect`؛ سوکت قطع شود.
9. بعد از logout، reconnect بدون cookie → `connect_error` با `unauthorized`.
10. آخرین سوکت قطع‌شده → کاربر در List با `online: false`.

---

## خارج از اسکوپ فعلی (عمداً نیست)

- Eventهای بیزینسی اتاق/چت/نوتیفیکیشن روی سوکت
- Broadcast تغییر presence به بقیهٔ کلاینت‌ها
- Auth با `Authorization: Bearer ...` به‌جای cookie (فعلاً فقط cookie)
- قطع اجباری کلاینت به‌خاطر miss heartbeat

اگر به event جدید نیاز دارید، با تیم بک‌اند هماهنگ کنید؛ تا آن زمان `config` + `heartbeat` + `session_ended` را پیاده کنید.

---

## نمونهٔ حداقل بدون React Hook

```ts
import { io } from 'socket.io-client';

const socket = io('/', {
  path: '/socket.io',
  withCredentials: true,
});

socket.on('connect', () => {
  console.log('connected', socket.id);
  setInterval(() => {
    socket.timeout(5000).emit('heartbeat', (err, ack) => {
      if (!err) console.log('ack', ack);
    });
  }, 25_000);
});

socket.on('connect_error', (err) => {
  console.error('connect_error', err.message);
});
```

با همین سه مورد (login + `withCredentials` + `heartbeat`) اتصال کلاینت React کامل است.
