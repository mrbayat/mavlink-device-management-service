# Socket.IO — Logout و قطع سوکت (Client Handoff)

این سند برای تیم فرانت (React) است. هدف: وقتی کاربر logout می‌کند، سوکت Management تمیز قطع شود و presence/`online` اشتباه نماند.

سند کامل اتصال: [`client-socket-io-react.md`](./client-socket-io-react.md)

---

## خلاصهٔ سریع

| مورد | مقدار |
|------|--------|
| API logout | `POST /api/management/v1/auth/logout` با `credentials: 'include'` |
| پاسخ موفق | `204` + پاک شدن cookieهای access/refresh |
| رفتار سرور روی سوکت | emit `session_ended` سپس force-disconnect همان session |
| Event سرور→کلاینت | `session_ended` |
| Payload | `{ "reason": "logout" }` |
| کار اجباری کلاینت | stop heartbeat + `socket.disconnect()` + پاک کردن ref/state لاگین |
| بعد از logout | دیگر reconnect نکنید تا login جدید |

---

## رفتار سرور (از قبل پیاده شده)

بعد از logout موفق برای همان session:

1. Refresh session در DB revoke می‌شود.
2. Cookieهای `management_access` / refresh پاک می‌شوند.
3. به همه سوکت‌های همان session این event فرستاده می‌شود:

```text
event: session_ended
```

```json
{
  "reason": "logout"
}
```

4. بلافاصله connection سوکت force-disconnect می‌شود (حتی اگر کلاینت کاری نکند).

> فقط سوکت‌های **همان session** قطع می‌شوند، نه sessionهای دیگر همان کاربر روی دستگاه/مرورگر دیگر.

---

## کارهایی که فرانت باید انجام دهد

### ۱) قبل از connect (یک‌بار)

روی سوکت listener برای `session_ended` بگذارید:

```ts
type SessionEndedPayload = {
  reason: 'logout' | 'password_changed';
};

socket.on('session_ended', (payload: SessionEndedPayload) => {
  stopHeartbeat();
  setLoggedIn(false); // یا معادل auth store
  // disconnect معمولاً بلافاصله از سمت سرور می‌آید؛ برای cleanup محلی:
  socket.disconnect();
});
```

### ۲) جریان logout (الزامی)

ترتیب پیشنهادی:

```ts
async function logout(socket: Socket | null) {
  // 1) HTTP logout
  const res = await fetch('/api/management/v1/auth/logout', {
    method: 'POST',
    credentials: 'include',
  });

  // 2) حتی اگر HTTP موفق نبود، برای UX محلی سوکت را ببندید
  //    (اگر 204 بود، سرور هم force-disconnect می‌کند)
  stopHeartbeat();
  socket?.disconnect();
  socketRef.current = null;

  // 3) state لاگین را false کنید تا hook دوباره connect نکند
  setLoggedIn(false);

  if (!res.ok) {
    throw new Error(`logout failed: ${res.status}`);
  }
}
```

### ۳) Cleanupهایی که نباید فراموش شوند

| کار | چرا |
|-----|-----|
| `clearInterval` تایمر heartbeat | وگرنه بعد از قطع، emit به سوکت مرده می‌زند |
| `socket.disconnect()` | قطع صریح سمت کلاینت + جلوگیری از reconnect ناخواسته |
| `socketRef = null` / dispose instance | جلوگیری از استفاده مجدد از سوکت منقضی |
| `isLoggedIn = false` | hook/`useManagementSocket(false)` دیگر connect نکند |
| `reconnection` را برای session مرده فعال نگذارید | بعد از logout نباید بدون login دوباره وصل شود |

اگر از الگوی `useManagementSocket(isLoggedIn)` استفاده می‌کنید، با `setLoggedIn(false)` همان cleanup unmount انجام می‌شود؛ باز هم در تابع logout صریحاً `disconnect` بزنید.

---

## نمونهٔ React (حداقل)

```tsx
import { useEffect, useRef } from 'react';
import type { Socket } from 'socket.io-client';
import { createManagementSocket } from './createManagementSocket';

export function useManagementSocket(enabled: boolean) {
  const socketRef = useRef<Socket | null>(null);
  const timerRef = useRef<number | undefined>(undefined);

  useEffect(() => {
    if (!enabled) return;

    const socket = createManagementSocket('');
    socketRef.current = socket;

    const stopHeartbeat = () => {
      if (timerRef.current !== undefined) {
        window.clearInterval(timerRef.current);
        timerRef.current = undefined;
      }
    };

    const onSessionEnded = () => {
      stopHeartbeat();
      socket.disconnect();
    };

    socket.on('session_ended', onSessionEnded);
    socket.connect();

    return () => {
      stopHeartbeat();
      socket.off('session_ended', onSessionEnded);
      socket.disconnect();
      socketRef.current = null;
    };
  }, [enabled]);

  return socketRef;
}

// در لایه auth:
async function handleLogout(
  socketRef: React.MutableRefObject<Socket | null>,
  setLoggedIn: (v: boolean) => void,
) {
  try {
    await fetch('/api/management/v1/auth/logout', {
      method: 'POST',
      credentials: 'include',
    });
  } finally {
    socketRef.current?.disconnect();
    socketRef.current = null;
    setLoggedIn(false);
  }
}
```

---

## change-password (مرتبط)

اگر `POST /auth/change-password` موفق شود:

- سرور `session_ended` با `{ "reason": "password_changed" }` می‌فرستد
- **همه** سوکت‌های آن کاربر قطع می‌شوند
- کلاینت باید مثل logout cleanup کند و کاربر را به صفحه login ببرد

برای logout معمولی فقط `reason: "logout"` را انتظار داشته باشید.

---

## Checklist پذیرش (QA فرانت)

- [ ] قبل از connect، listenerی روی `session_ended` ثبت شده است.
- [ ] بعد از `POST /logout` موفق، تایمر heartbeat متوقف می‌شود.
- [ ] `socket.disconnect()` صدا می‌شود و ref پاک می‌شود.
- [ ] state لاگین false می‌شود و سوکت دوباره خودش connect نمی‌شود.
- [ ] event `session_ended` با `reason: "logout"` دریافت می‌شود (یا حداقل `disconnect` از سرور).
- [ ] تلاش reconnect بدون login → `connect_error` با `unauthorized`.
- [ ] در List کاربران، بعد از قطع آخرین سوکت، `online: false` می‌شود.
- [ ] چند تب با همان session: با logout یکی، بقیه هم قطع می‌شوند.

---

## اشتباهات رایج

| اشتباه | نتیجه |
|--------|--------|
| فقط cookie را پاک کردن بدون `disconnect` | تا force-disconnect سرور، heartbeat/local state زنده می‌ماند |
| نگه داشتن `enabled=true` بعد از logout | hook دوباره connect می‌کند و با cookie خالی `unauthorized` می‌گیرد |
| نادیده گرفتن `session_ended` | cleanup دیر یا ناقص (به‌خصوص در تب‌های دیگر) |
| reconnect خودکار بعد از logout | loop خطا یا presence اشتباه |

---

## خارج از اسکوپ این handoff

- پیاده‌سازی HTTP login/refresh
- eventهای بیزینسی دیگر روی سوکت
- قطع به‌خاطر miss شدن heartbeat (فعلاً از سرور انجام نمی‌شود)
