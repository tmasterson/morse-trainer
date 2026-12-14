Name:           morse-trainer
Version:        @VERSION@
Release:        1%{?dist}
Summary:        Cross-platform terminal Morse trainer
License:        MIT
Requires:       alsa-lib

%description
Learn Morse characters, listen to QSOs, and practice copying them.

%prep

%build

%install
install -D -m 0755 %{_sourcedir}/morse-trainer %{buildroot}%{_bindir}/morse-trainer

%files
%{_bindir}/morse-trainer
