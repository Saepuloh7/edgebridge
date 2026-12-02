# edgebridge

HTTP lookup gateway: `IP:port` publik + header `api-key`, meneruskan request ke
proses bridge di localhost. Statis, tanpa dependensi, satu binary.

## Kontrak

| Method | Path | Keterangan |
|---|---|---|
| GET | `/api/v1/kendaraan/nopol?value=AD1337AD` | lookup A |
| GET | `/api/v1/kendaraan/noka?value=<rangka>` | lookup B |
| GET | `/api/v1/kendaraan/nosin?value=<mesin>` | lookup C |
| GET | `/api/v1/kendaraan/nik?value=<16 digit>` | lookup D |
| GET | `/api/v1/kendaraan/nama?value=<nama>` | lookup E |
| POST | `/api/v1/kendaraan/search` | body `{"nopol"\|"noka"\|"nosin"\|"nik"\|"nama": "..."}` |
| GET | `/health/live` | proses hidup |
| GET | `/health/ready` | bridge hidup |

Auth: header `api-key` atau `X-API-Key`. 401 tanpa key, 400 parameter salah, 504 bridge tidak terjangkau.

## Konfigurasi (env)

```
API_KEYS=<key1>,<key2>        # wajib; server menolak start kalau kosong
BRIDGE_URL=http://127.0.0.1:8765
LISTEN=0.0.0.0:8001
```

## Deploy

```bash
install -m755 edgebridge-linux-amd64 /usr/local/bin/edgebridge
cat >/etc/edgebridge.env <<'EOF'
API_KEYS=<ganti>
BRIDGE_URL=http://127.0.0.1:8765
LISTEN=0.0.0.0:8001
EOF
chmod 600 /etc/edgebridge.env
install -m644 edgebridge.service /etc/systemd/system/
systemctl daemon-reload && systemctl enable --now edgebridge
```

Prasyarat di host yang sama: proses bridge mendengarkan `127.0.0.1:8765`.
Port itu tidak boleh diekspos ke publik.

## Uji

```bash
curl -s localhost:8001/health/ready
curl -s -H 'api-key: <key>' 'localhost:8001/api/v1/kendaraan/nopol?value=AD1337AD'
curl -s -o /dev/null -w '%{http_code}\n' 'localhost:8001/api/v1/kendaraan/nopol?value=X'   # 401
```

Klien: `baseUrl=http://<ip>:8001`, header `api-key: <key>`.

## Batas

- Bridge memproses serial: satu request per waktu, balasan tanpa ID korelasi.
- Timeout klien 75s (bridge default 60s).
