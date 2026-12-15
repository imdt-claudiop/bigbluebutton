#!/bin/bash
# $1 is "remove" or "purge" on removal and "upgrade" while a new version replaces this one
if [ "$1" = "remove" ] || [ "$1" = "purge" ]; then
	if [ -r /usr/share/bbb-libreoffice-image/image-name ] && which docker > /dev/null; then
		docker image rm "$(cat /usr/share/bbb-libreoffice-image/image-name)" > /dev/null 2>&1 || true
	fi
	rm -f /usr/share/bbb-libreoffice-image/image-name /usr/share/bbb-libreoffice-image/image-name.tmp
	rmdir /usr/share/bbb-libreoffice-image 2>/dev/null || true
fi

exit 0
