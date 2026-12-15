#!/bin/bash -e
# Unpacking this package replaces /etc/sudoers.d/zzz-bbb-docker-libreoffice with the file it ships, and
# apt unpacks it long before bbb-libreoffice-image is configured. Until that postinst has written the
# new name to image-name, convert-local.sh still runs the image named there, and only the rules that
# were in force before the unpack allow it. A copy of them stays until the image name is written
# (see bbb-libreoffice-image and the postinst of this package). A name with a dot is not read by
# sudo, so a half-written file is never a rule
target=/etc/sudoers.d/zzz-bbb-docker-libreoffice
previous=$target-previous
if [ -f "$target" ]; then
	cp "$target" "$previous.tmp"
	chmod 0440 "$previous.tmp"
	chown root:root "$previous.tmp" 2>/dev/null || true
	if visudo -c -f "$previous.tmp" > /dev/null; then
		mv -f "$previous.tmp" "$previous"
	else
		rm -f "$previous.tmp"
	fi
fi

exit 0
