#!/bin/bash -e


# $1 is "upgrade" while a new version replaces this one: its before-install.sh has just made the copy
# of the rules in force, which must stay until the image name is written
if [ "$1" = "remove" ] || [ "$1" = "purge" ]; then
	rm -f /etc/sudoers.d/zzz-bbb-docker-libreoffice-previous /etc/sudoers.d/zzz-bbb-docker-libreoffice-previous.tmp
fi

if [ $1 == 0 ]; then
  rm -rf /etc/sudoers.d/zzz-bbb-docker-libreoffice
fi
