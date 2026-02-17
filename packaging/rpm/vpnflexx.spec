Name:           vpnflexx
Version:        0.3.0
Release:        1%{?dist}
Summary:        Linux VPN desktop app with config import and WireGuard connect
License:        MIT
BuildArch:      x86_64
Source0:        %{name}-%{version}.tar.gz

%description
vpnflexx is a Linux VPN desktop app providing VPN link import and
WireGuard connection management via NetworkManager.

%prep
%autosetup -c -T

tar -xzf %{SOURCE0} -C .

%build
# prebuilt binary package

%install
mkdir -p %{buildroot}/usr/bin
mkdir -p %{buildroot}/usr/share/applications
install -m 0755 usr/bin/vpnflexx-desktop %{buildroot}/usr/bin/vpnflexx-desktop
install -m 0644 usr/share/applications/vpnflexx.desktop %{buildroot}/usr/share/applications/vpnflexx.desktop

%files
/usr/bin/vpnflexx-desktop
/usr/share/applications/vpnflexx.desktop

%changelog
* Tue Feb 17 2026 vpnflexx team <devnull@example.com> - 0.3.0-1
- Desktop app packaging for VPNFlexx
