APP_NAME=vpnflexx-desktop
CLI_NAME=vpnflexx
VERSION=0.3.0
ARCH=amd64
DIST=dist

.PHONY: build build-cli test clean package-deb package-rpm

build:
	mkdir -p $(DIST)
	go build -o $(DIST)/$(APP_NAME) ./cmd/vpnflexx-desktop

build-cli:
	mkdir -p $(DIST)
	go build -o $(DIST)/$(CLI_NAME) ./cmd/vpnflexx

test:
	go test ./...

clean:
	rm -rf $(DIST)

package-deb: build
	mkdir -p $(DIST)/deb/DEBIAN $(DIST)/deb/usr/bin $(DIST)/deb/usr/share/applications
	cp packaging/debian/DEBIAN/control $(DIST)/deb/DEBIAN/control
	cp $(DIST)/$(APP_NAME) $(DIST)/deb/usr/bin/$(APP_NAME)
	cp packaging/linux/vpnflexx.desktop $(DIST)/deb/usr/share/applications/vpnflexx.desktop
	dpkg-deb --build $(DIST)/deb $(DIST)/vpnflexx_$(VERSION)_$(ARCH).deb

package-rpm: build
	mkdir -p dist/rpmbuild/BUILD dist/rpmbuild/RPMS dist/rpmbuild/SOURCES dist/rpmbuild/SPECS dist/rpmbuild/SRPMS
	cp packaging/rpm/vpnflexx.spec dist/rpmbuild/SPECS/
	mkdir -p dist/root/usr/bin dist/root/usr/share/applications
	cp $(DIST)/$(APP_NAME) dist/root/usr/bin/$(APP_NAME)
	cp packaging/linux/vpnflexx.desktop dist/root/usr/share/applications/vpnflexx.desktop
	tar -C dist/root -czf dist/rpmbuild/SOURCES/vpnflexx-$(VERSION).tar.gz .
	if command -v rpmbuild >/dev/null 2>&1; then \
		rpmbuild --define "_topdir $(PWD)/dist/rpmbuild" -ba dist/rpmbuild/SPECS/vpnflexx.spec; \
	else \
		echo "rpmbuild not found; prepared dist/rpmbuild with spec and sources"; \
	fi
