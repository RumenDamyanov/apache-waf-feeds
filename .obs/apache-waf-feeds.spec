#
# spec file for package apache-waf-feeds
#
# Copyright (c) 2026 Rumen Damyanov
# SPDX-License-Identifier: Apache-2.0

%global debug_package %{nil}

Name:           apache-waf-feeds
Version:        0.1.0
Release:        1%{?dist}
Summary:        apache-waf-feeds service

License:        Apache-2.0
URL:            https://github.com/RumenDamyanov/apache-waf-feeds
Source0:        %{name}-%{version}.tar.gz

BuildRequires:  golang >= 1.21
BuildRequires:  make

%if 0%{?suse_version}
Requires(pre):  shadow
%else
Requires(pre):  shadow-utils
%endif

%description
Apache WAF ecosystem service. See project README for details.

%prep
%setup -q

%build
make build VERSION=%{version}

%install
install -D -m 0755 apache-waf-feeds %{buildroot}/usr/bin/apache-waf-feeds
install -D -m 0644 dist/apache-waf-feeds.service %{buildroot}/usr/lib/systemd/system/apache-waf-feeds.service
install -D -m 0640 conf/config.example.yaml %{buildroot}/etc/apache-waf-feeds/config.yaml

%pre
getent group apache-waf-feeds >/dev/null || groupadd -r apache-waf-feeds
getent passwd apache-waf-feeds >/dev/null || \
    useradd -r -g apache-waf-feeds -d / -s /sbin/nologin \
    -c "apache-waf-feeds service account" apache-waf-feeds
exit 0

%post
%systemd_post apache-waf-feeds.service

%preun
%systemd_preun apache-waf-feeds.service

%postun
%systemd_postun_with_restart apache-waf-feeds.service

%files
/usr/bin/apache-waf-feeds
/usr/lib/systemd/system/apache-waf-feeds.service
%dir /etc/apache-waf-feeds
%config(noreplace) /etc/apache-waf-feeds/config.yaml
%license LICENSE.md
%doc README.md

%changelog
* Sat Apr 04 2026 Rumen Damyanov <contact@rumenx.com> - 0.1.0-1
- Initial release
