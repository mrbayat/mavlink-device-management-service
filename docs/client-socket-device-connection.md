# Socket.IO — Event `device_connection` (Client Handoff)

این سند برای تیم فرانت است. هدف: وقتی DM Link یا GCS Controller واقعاً online/offline می‌شود، UI زنده به‌روز شود.

سندهای مرتبط:
- [`client-socket-io-react.md`](./client-socket-io-react.md)
- [`client-socket-logout.md`](./client-socket-logout.md)

---

## خلاصهٔ سریع

| مورد | مقدار |
|------|--------|
| Room | `device_presence` (سرور بعد از auth خودکار Join می‌کند؛ کلاینت چیزی Join نکند) |
| Event | `device_connection` |
| جهت | سرور → کلاینت |
| `status` | فقط `connected` \| `disconnected` |
| `device_type` | فقط `dm_link` \| `gcs_controller` |

---

## رفتار سرور

1. بعد از handshake موفق، سوکت به room ثابت `device_presence` join می‌شود.
2. وقتی status واقعی endpoint عوض شود (Kafka presence / stale recovery)، سرور به همهٔ اعضای room این event را می‌فرستد.
3. روی disconnect سوکت، از room خارج می‌شود.

کلاینت **نباید** خودش `join` بزند؛ فقط listen کند.

---

## Payload

### connected

```json
{
  "device_type": "dm_link",
  "status": "connected",
  "id": "01900000-0000-7000-8000-0000000000aa",
  "device_info": {
    "display_name": "Hangar-1",
    "identifier_id": 1000
  }
}
```

### disconnected

```json
{
  "device_type": "gcs_controller",
  "status": "disconnected",
  "id": "01900000-0000-7000-8000-0000000000bb",
  "device_info": {
    "display_name": "GCS-A",
    "identifier_id": 2000
  }
}
```

| فیلد | نوع | معنی |
|------|-----|------|
| `device_type` | string | `dm_link` یا `gcs_controller` |
| `status` | string | `connected` یا `disconnected` |
| `id` | string (UUID) | شناسهٔ رکورد endpoint |
| `device_info.display_name` | string | نام نمایشی |
| `device_info.identifier_id` | number (int64) | شناسهٔ عددی دامنه |

فیلد اضافه (`session_id`, `reason`, …) روی wire نیست.

---

## پیاده‌سازی کلاینت

```ts
type DeviceConnectionPayload = {
  device_type: 'dm_link' | 'gcs_controller';
  status: 'connected' | 'disconnected';
  id: string;
  device_info: {
    display_name: string;
    identifier_id: number;
  };
};

socket.on('device_connection', (ev: DeviceConnectionPayload) => {
  // به‌روز کردن لیست DM Link / GCS در store (مثلاً online flag)
});
```

---

## Checklist پذیرش

- [ ] بعد از connect، بدون join دستی، `device_connection` دریافت می‌شود.
- [ ] `status=connected` و `disconnected` هر دو handle می‌شوند.
- [ ] `device_type` فقط دو مقدار بالا است.
- [ ] با `id` همان ردیف در UI پیدا و به‌روز می‌شود.
- [ ] بعد از logout / `session_ended`، listenerها cleanup می‌شوند.

---

## خارج از اسکوپ

- کلاینت Join/Leave برای room
- دو ایونت جدا به‌جای `status`
- Presence کاربر Management (`online` روی users) — جدا از این event است
