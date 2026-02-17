Name:           vpnflexx
Version:        0.2.0
Release:        1%{?dist}
Summary:        Linux VPN client core MVP with kill switch and config import
License:        MIT
BuildArch:      x86_64
Source0:        %{name}-%{version}.tar.gz

%description
vpnflexx is a Linux VPN client core MVP providing protocol link import,
kill-switch nftables policy generation, and leak-protection foundations.

%prep
%autosetup -c -T

tar -xzf %{SOURCE0} -C .

%build
# prebuilt binary package

%install
mkdir -p %{buildroot}/usr/bin
install -m 0755 usr/bin/vpnflexx %{buildroot}/usr/bin/vpnflexx

%files
/usr/bin/vpnflexx

%changelog
* Tue Feb 17 2026 vpnflexx team <devnull@example.com> - 0.2.0-1
- Initial rpm package for vpnflexx binary MVP
