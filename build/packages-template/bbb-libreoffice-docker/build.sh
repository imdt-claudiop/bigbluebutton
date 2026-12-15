#!/bin/bash -ex

TARGET=`basename $(pwd)`


PACKAGE=$(echo $TARGET | cut -d'_' -f1)
VERSION=$(echo $TARGET | cut -d'_' -f2)
DISTRO=$(echo $TARGET | cut -d'_' -f3)

DIRS="/usr/share/bbb-libreoffice /usr/share/bbb-libreoffice-conversion"
for dir in $DIRS; do
  mkdir -p staging$dir
  DIRECTORIES="$DIRECTORIES --directories $dir"
done

##

# The rule for the image of this build and for the name bbb-soffice, which convert-local.sh uses until
# bbb-libreoffice-image has written the image-name file. render-sudoers.sh later narrows it to the one
# image in use. Shipped (not only written by the postinst) so that a first install, or one with the
# image package already configured, has a rule at once. During an upgrade the rules in force before the
# unpack stay in force, as a copy made by before-install.sh, until the image name is written
REF=$(head -n 1 docker/Dockerfile | cut -d ' ' -f 2)
IMAGE_NAME="bbb-soffice:$(echo "${REF%@*}" | cut -d : -f 2)"
if [ $DISTRO != "amzn2" ]; then 
  mkdir -p staging/etc/sudoers.d
  assets/render-sudoers.sh --print "$IMAGE_NAME" bbb-soffice > staging/etc/sudoers.d/zzz-bbb-docker-libreoffice
  chmod 0440 staging/etc/sudoers.d/zzz-bbb-docker-libreoffice
fi

cp assets/convert-local.sh  staging/usr/share/bbb-libreoffice-conversion/convert-cool.sh
cp assets/convert-local.sh  staging/usr/share/bbb-libreoffice-conversion/convert-local.sh
cp assets/convert-remote.sh staging/usr/share/bbb-libreoffice-conversion/convert-remote.sh
cp assets/render-sudoers.sh staging/usr/share/bbb-libreoffice-conversion/render-sudoers.sh
cp assets/zzz-bbb-docker-libreoffice.template staging/usr/share/bbb-libreoffice-conversion/zzz-bbb-docker-libreoffice.template

chmod +x staging/usr/share/bbb-libreoffice-conversion/convert-cool.sh
chmod +x staging/usr/share/bbb-libreoffice-conversion/convert-local.sh
chmod +x staging/usr/share/bbb-libreoffice-conversion/convert-remote.sh
chmod +x staging/usr/share/bbb-libreoffice-conversion/render-sudoers.sh


# Mounted read-only into the LibreOffice container by convert-local.sh to save speaker notes
mkdir -p staging/usr/share/bbb-libreoffice/speaker-notes
install -m 0644 speaker-notes/speaker-notes.py speaker-notes/convert-with-speaker-notes.sh staging/usr/share/bbb-libreoffice/speaker-notes/

##

. ./opts-$DISTRO.sh

fpm -s dir -C ./staging -n $PACKAGE \
    --version $VERSION --epoch $EPOCH \
    --before-install before-install.sh      \
    --after-install after-install.sh        \
    --before-remove before-remove.sh        \
    --after-remove after-remove.sh          \
    --deb-no-default-config-files           \
    --description "BigBlueButton setup for LibreOffice running in docker" \
    $DIRECTORIES \
    $OPTS
