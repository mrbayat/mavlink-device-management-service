# Socket.IO — Event `config` (Client Handoff)

این سند فقط برای پیاده‌سازی event `config` در کلاینت است.

---

## رفتار سرور

بعد از **handshake موفق** (cookie `management_access` معتبر + نقش `ADMIN`/`SUPERADMIN`)، سرور **خودکار و یک‌بار** event زیر را به همان سوکت می‌فرستد:

| مورد | مقدار |
|------|--------|
| جهت | سرور → کلاینت |
| نام event | `config` |
| زمان ارسال | بلافاصله بعد از `connect` (push؛ request لازم نیست) |
| تکرار | در هر اتصال جدید / reconnect دوباره ارسال می‌شود |

کلاینت **نباید** برای گرفتن config چیزی emit کند؛ فقط listener بگذارد.

---

## Payload

```json
{
  "heartbeat_interval_ms": 25000
}
```

| فیلد | نوع | معنی |
|------|-----|------|
| `heartbeat_interval_ms` | `number` (ms) | بازهٔ پیشنهادی/الزامی برای emit کردن event `heartbeat` |

مقدار فعلی محیط‌ها معمولاً `25000` است، ولی **hard-code نکنید**؛ همیشه از همین payload بخوانید.

---

## Path اتصال

| محیط | Origin مثال | `path` کلاینت Socket.IO |
|------|-------------|-------------------------|
| Local / مستقیم به سرویس | `http://127.0.0.1:8080` | `/socket.io` |
| پشت nginx عمومی | `https://mavlink.oracium.ir` | `/ws` |

```ts
io(baseURL, {
  path: socketPath, // '/socket.io' یا '/ws'
  withCredentials: true,
  transports: ['websocket', 'polling'],
});
```

---

## قرارداد پیاده‌سازی کلاینت

1. بعد از login موفق، سوکت را connect کنید.
2. **قبل از connect** (یا همزمان) روی `config` listener بگذارید تا event از دست نرود.
3. با رسیدن `config`، تایمر `heartbeat` را با `heartbeat_interval_ms` تنظیم/ری‌استارت کنید.
4. اگر `config` دیر رسید، موقتاً با fallback (مثلاً `25000`) شروع کنید و با رسیدن `config` جایگزین کنید.
5. روی disconnect تایمر را پاک کنید؛ بعد از reconnect منتظر `config` جدید بمانید.

### TypeScript

```ts
type SocketClientConfig = {
  heartbeat_interval_ms: number;
};

socket.on('config', (cfg: SocketClientConfig) => {
  const ms = Number(cfg?.heartbeat_interval_ms);
  const intervalMs = Number.isFinite(ms) && ms > 0 ? ms : 25_000;
  startHeartbeatLoop(intervalMs);
});
```

### ارتباط با `heartbeat`

| Event | جهت | نقش |
|-------|-----|-----|
| `config` | سرور → کلاینت | اعلام interval |
| `heartbeat` | کلاینت → سرور | keepalive + به‌روز نگه داشتن presence |

نمونهٔ emit:

```ts
socket.timeout(5000).emit('heartbeat', (err, ack) => {
  // ack موفق: { ok: true, server_time: "2026-11-16T10:26:08Z" }
});
```

Ack:

```json
{ "ok": true, "server_time": "2026-11-16T10:26:08Z" }
```

`server_time` همیشه UTC با پسوند `Z` (RFC3339) است.

---

## Checklist پذیرش

- [ ] بعد از connect، event `config` دریافت می‌شود.
- [ ] `heartbeat_interval_ms` عدد مثبت است.
- [ ] تایمر heartbeat دقیقاً از همین مقدار تغذیه می‌شود (نه ثابت hard-code).
- [ ] هر tick یک `heartbeat` با ack موفق می‌آید.
- [ ] بعد از reconnect دوباره `config` می‌آید و interval اعمال می‌شود.
- [ ] بدون cookie / نقش غیرمجاز، connect با `unauthorized`/`forbidden` رد می‌شود (و طبیعتاً `config` نمی‌آید).

---

## نکتهٔ مهم

لیست کاربران (`online` / `last_activity_at`) از API خوانده می‌شود؛ سوکت فعلاً event بیزینسی جدا برای presence به کلاینت نمی‌فرستد. نقش `config` فقط تنظیم runtime کلاینت (الان: بازهٔ heartbeat) است.

برای قطع سوکت بعد از logout / change-password، event `session_ended` و دستورالعمل کلاینت را در [`client-socket-io-react.md`](./client-socket-io-react.md) ببینید.
