APP_NAME=vpnflexx
VERSION=0.2.0
ARCH=amd64
DIST=dist

.PHONY: build test clean package-deb package-rpm

build:
	mkdir -p $(DIST)
	go build -o $(DIST)/$(APP_NAME) ./cmd/vpnflexx

test:
	go test ./...

clean:
	rm -rf $(DIST)

package-deb: build
	mkdir -p $(DIST)/deb/DEBIAN $(DIST)/deb/usr/bin
	cp packaging/debian/DEBIAN/control $(DIST)/deb/DEBIAN/control
	cp $(DIST)/$(APP_NAME) $(DIST)/deb/usr/bin/$(APP_NAME)
	dpkg-deb --build $(DIST)/deb $(DIST)/$(APP_NAME)_$(VERSION)_$(ARCH).deb

package-rpm: build
	mkdir -p dist/rpmbuild/BUILD dist/rpmbuild/RPMS dist/rpmbuild/SOURCES dist/rpmbuild/SPECS dist/rpmbuild/SRPMS
	cp packaging/rpm/vpnflexx.spec dist/rpmbuild/SPECS/
	mkdir -p dist/root/usr/bin
	cp $(DIST)/$(APP_NAME) dist/root/usr/bin/$(APP_NAME)
	tar -C dist/root -czf dist/rpmbuild/SOURCES/$(APP_NAME)-$(VERSION).tar.gz .
	if command -v rpmbuild >/dev/null 2>&1; then \
		rpmbuild --define "_topdir $(PWD)/dist/rpmbuild" -ba dist/rpmbuild/SPECS/vpnflexx.spec; \
	else \
		echo "rpmbuild not found; prepared dist/rpmbuild with spec and sources"; \
	fi
