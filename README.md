# vpnflexx-linux-fork

> [!WARNING]
> ПРИЛОЖЕНИЕ БЫЛО ПОЛНОСТЬЮ СГЕНЕНЕРИРОВАНО ЧЕРЕЗ НЕИРОСЕТЬ!!! Это тестовый проект с полседующими обновлениями, разработчик это не скрывает. Хоть и при том что некотырые ошибки разработчик фиксит сам.

`vpnflexx` — прототип **Linux VPN-приложения** (бинарник), ориентированный на Fedora/Debian-совместимые системы с упаковкой в `.rpm` и `.deb`.

## Что уже есть в этом MVP (не Python-скрипт)

- Нативный CLI-бинарник `vpnflexx` на Go.
- Импорт VPN-ссылок из файла: `WireGuard`, `VLESS`, `VMess`, `Trojan`, `Shadowsocks (ss)`, `SOCKS`.
- Генерация `nftables`-политики для:
  - **Kill Switch** (default deny вне VPN-интерфейса),
  - **DNS leak protection** (DNS только через VPN-интерфейс),
  - **IPv6 leak protection** (блок IPv6-исходящих при необходимости),
  - базового **Split tunneling** (allow-list приложений как policy-note для дальнейшей интеграции c cgroups/net_cls).
- Каталог функционала с текущим статусом: implemented/planned.

## Команды

```bash
go build -o vpnflexx ./cmd/vpnflexx
./vpnflexx import -file ./configs.txt
./vpnflexx features
./vpnflexx render-killswitch --vpn-if tun0 --allow-lan=true --block-ipv6=true --direct-apps firefox,instagram
```

## Пакетирование

### DEB

```bash
make package-deb
```

Результат: `dist/vpnflexx_0.2.0_amd64.deb`

### RPM

```bash
make package-rpm
```

- Если `rpmbuild` доступен, будет создан RPM.
- Если `rpmbuild` отсутствует, останется готовый spec-файл `packaging/rpm/vpnflexx.spec` и подготовленное дерево `dist/rpmbuild/`.

## По вашему списку функций

### База
- Kill Switch — **implemented** (генерация правил).
- Split Tunneling — **implemented (policy foundation)**.
- WireGuard / VLESS / Shadowsocks — **implemented (парсер и нормализация конфигов)**.
- DNS/IPv6 Leak Protection — **implemented**.
- Автоподключение при смене сети — **planned** (следующий шаг: NetworkManager dispatcher/systemd unit).
- No-Logs Policy + независимый аудит — **planned** (требуется юридическая политика и внешний аудит).

### Advanced
Stealth Mode, Double VPN, Post-Quantum, Threat Protection, Meshnet, SmartDNS, динамический выбор порта — добавлены в каталог как roadmap и готовы к поэтапной реализации в следующих итерациях.
