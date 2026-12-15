#!/bin/bash -e


rm -f /etc/sudoers.d/zzz-bbb-docker-libreoffice-previous /etc/sudoers.d/zzz-bbb-docker-libreoffice-previous.tmp

if [ $1 == 0 ]; then
  rm -rf /etc/sudoers.d/zzz-bbb-docker-libreoffice
fi
