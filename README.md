# vpnflexx-linux-fork

`vpnflexx` — прототип **Linux VPN desktop-приложения** для импорта конфигов и подключения к VPN.

## Что умеет приложение сейчас

- Графическое окно (Desktop App), а не только CLI.
- Импорт VPN-ссылок из файла: `WireGuard`, `VLESS`, `VMess`, `Trojan`, `Shadowsocks (ss)`, `SOCKS`.
- Выбор импортированного сервера в списке.
- Подключение/отключение для **WireGuard** через NetworkManager (`nmcli`).
- Kill Switch генератор правил (`nftables`) в CLI-модуле.

> Примечание: для VLESS/VMess/Trojan/SS/SOCKS пока реализован импорт в GUI. Полноценный runtime-connect backend для этих протоколов будет добавлен следующими итерациями (xray/sing-box).

## Запуск desktop-приложения

```bash
make build
./dist/vpnflexx-desktop
```

## Дополнительный CLI (технический)

```bash
make build-cli
./dist/vpnflexx features
./dist/vpnflexx render-killswitch --vpn-if tun0
```

## Пакетирование

### DEB

```bash
make package-deb
```

Результат: `dist/vpnflexx_0.3.0_amd64.deb`

### RPM

```bash
make package-rpm
```

- Если `rpmbuild` доступен, будет создан RPM.
- Если `rpmbuild` отсутствует, останется готовый spec-файл `packaging/rpm/vpnflexx.spec` и подготовленное дерево `dist/rpmbuild/`.

## Документация для новичков

- Пошаговый гайд для тех, кто только поставил Linux: `docs/NOVICE_GUIDE_RU.md`.
