# VPNFlexx для супер-новичков (Linux + графическое приложение)

Этот гайд для тех, кто только поставил Linux и хочет пользоваться VPNFlexx **через окно приложения**, а не через командную строку.

## 1) Установка нужных пакетов

### Fedora

```bash
sudo dnf install -y golang make network-manager nm-connection-editor
```

### Ubuntu / Debian

```bash
sudo apt update
sudo apt install -y golang make network-manager network-manager-gnome
```

## 2) Сборка приложения

```bash
cd /workspace/vpnflexx-linux-fork
make build
```

После этого будет файл:

```text
dist/vpnflexx-desktop
```

## 3) Запуск окна приложения

```bash
./dist/vpnflexx-desktop
```

Откроется окно VPNFlexx.

## 4) Импорт конфигов

1. Нажмите **«Импорт из файла»**.
2. Выберите `.txt` файл с VPN-ссылками.
3. Конфиги появятся в списке.

Поддерживается импорт: WireGuard, VLESS, VMess, Trojan, Shadowsocks, SOCKS.

## 5) Подключение к VPN

1. Кликните по конфигу в списке.
2. Нажмите **«Подключиться»**.
3. Для отключения нажмите **«Отключиться»**.

> Сейчас прямое подключение реализовано для **WireGuard** через NetworkManager (`nmcli`).

## 6) Сборка установочного пакета

### DEB

```bash
make package-deb
```

Пакет будет в:

```text
dist/vpnflexx_0.3.0_amd64.deb
```

Установка:

```bash
sudo apt install ./dist/vpnflexx_0.3.0_amd64.deb
```

### RPM

```bash
make package-rpm
```

Если есть `rpmbuild`, получится `.rpm`. Иначе подготовится папка `dist/rpmbuild/` для сборки на Fedora-машине с `rpm-build`.

## 7) Частые проблемы

- **Ничего не подключается**: проверьте, что `NetworkManager` запущен.
- **Нужны права**: подключение через `nmcli` может требовать sudo/polkit-настроек.
- **Не открывается окно**: проверьте, что у вас есть графическая сессия (Wayland/X11).

