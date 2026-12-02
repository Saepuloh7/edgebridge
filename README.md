# nopol-api

HTTP API di atas userbot Telegram (`nopol-bridge`). Pola sama seperti API Pajak/AHU:
`IP:port` publik + header `api-key`. Statis, tanpa dependensi, satu binary.

## Kontrak

| Method | Path | Keterangan |
|---|---|---|
| GET | `/api/v1/kendaraan/nopol?value=AD1337AD` | nopol |
| GET | `/api/v1/kendaraan/noka?value=<rangka>` | nomor rangka |
| GET | `/api/v1/kendaraan/nosin?value=<mesin>` | nomor mesin |
| GET | `/api/v1/kendaraan/nik?value=<16 digit>` | NIK pemilik |
| GET | `/api/v1/kendaraan/nama?value=<nama>` | nama pemilik |
| POST | `/api/v1/kendaraan/search` | body `{"nopol"\|"noka"\|"nosin"\|"nik"\|"nama": "..."}` |
| GET | `/health/live` | proses hidup |
| GET | `/health/ready` | bridge Telegram hidup |

Auth: header `api-key` atau `X-API-Key`. 401 tanpa key, 400 parameter salah, 504 bridge tidak terjangkau.

## Konfigurasi (env)

```
API_KEYS=<key1>,<key2>        # wajib; server menolak start kalau kosong
BRIDGE_URL=http://127.0.0.1:8765
LISTEN=0.0.0.0:8001
```

## Deploy

```bash
install -m755 nopol-api-linux-amd64 /usr/local/bin/nopol-api
cat >/etc/nopol-api.env <<'EOF'
API_KEYS=<ganti>
BRIDGE_URL=http://127.0.0.1:8765
LISTEN=0.0.0.0:8001
EOF
chmod 600 /etc/nopol-api.env
install -m644 nopol-api.service /etc/systemd/system/
systemctl daemon-reload && systemctl enable --now nopol-api
```

Prasyarat di host yang sama: `nopol-bridge` jalan (`nohup python3 nopolbot.py`, 127.0.0.1:8765)
beserta `nopol_session.session` dan `TG_API_ID`/`TG_API_HASH`. Port 8765 jangan diekspos.

## Uji

```bash
curl -s localhost:8001/health/ready
curl -s -H 'api-key: <key>' 'localhost:8001/api/v1/kendaraan/nopol?value=AD1337AD'
curl -s -o /dev/null -w '%{http_code}\n' 'localhost:8001/api/v1/kendaraan/nopol?value=X'   # 401
```

Postman: Environment baru `Kendaraan API - <ip>` → `baseUrl=http://<ip>:8001`, `apiKey=<key>`;
request pakai header `api-key: {{apiKey}}`.

## Batas

- Antrean serial di bridge: satu request per waktu, balasan bot tanpa ID korelasi.
- Timeout klien 75s (bridge default 60s).
- Userbot = akun pribadi di luar Telegram Bot API resmi.
