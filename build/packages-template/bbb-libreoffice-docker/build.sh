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

# The shipped file covers two kinds of command. The rules with --pull=never, which the convert-local.sh
# of this package runs, for the image of this build and for the name bbb-soffice (the name it uses until
# bbb-libreoffice-image has written the image-name file), and the two rules of the layout before this
# package verbatim (image bbb-soffice, no --pull=never), which the convert-local.sh of that layout runs. During
# an upgrade the new file is unpacked while a conversion of the old script can still be running, and
# without the old rules sudo refuses it. They allow only what was allowed before the upgrade, and
# render-sudoers.sh drops them when the postinst of either package writes the file again, narrowed to
# the one image in use. That leaves one instant of the upgrade where a conversion of the old script that
# started before the unpack and has not asked sudo yet can still be refused (the cause is not proven;
# measured: none in 120 conversions in one upgrade test, 1 in 120 in another). The file is shipped,
# and not only written by the postinst, so that unpacking this package, or an
# image package with the same tag does not leave a moment where the rule and the script disagree
REF=$(head -n 1 docker/Dockerfile | cut -d ' ' -f 2)
IMAGE_NAME="bbb-soffice:$(echo "${REF%@*}" | cut -d : -f 2)"
if [ $DISTRO != "amzn2" ]; then 
  mkdir -p staging/etc/sudoers.d
  assets/render-sudoers.sh --print "$IMAGE_NAME" bbb-soffice > staging/etc/sudoers.d/zzz-bbb-docker-libreoffice
  cat >> staging/etc/sudoers.d/zzz-bbb-docker-libreoffice << 'EOF_OLD_RULES'
bigbluebutton ALL=(ALL) NOPASSWD: /usr/bin/docker run --rm --memory=1g --memory-swap=1g --network none --env=HOME=/tmp/ -w /tmp/ --user=[0-9][0-9][0-9][0-9][0-9] -v /tmp/bbb-soffice-bigbluebutton/tmp.[0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z]/\:/data/ -v /usr/share/fonts/\:/usr/share/fonts/\:ro -v /usr/share/fontconfig/\:/usr/share/fontconfig/\:ro -v /etc/fonts/\:/etc/fonts/\:ro -v /var/cache/fontconfig/\:/var/cache/fontconfig/\:ro --rm bbb-soffice sh -c timeout [0-9][0-9][0-9]s /usr/bin/soffice -env\:UserInstallation=file\:///tmp/ --convert-to pdf --outdir /data /data/file
bigbluebutton ALL=(ALL) NOPASSWD: /usr/bin/docker run --rm --memory=1g --memory-swap=1g --network none --env=HOME=/tmp/ -w /tmp/ --user=[0-9][0-9][0-9][0-9][0-9] -v /tmp/bbb-soffice-bigbluebutton/tmp.[0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z][0-9a-zA-Z]/\:/data/ -v /usr/share/fonts/\:/usr/share/fonts/\:ro -v /usr/share/fontconfig/\:/usr/share/fontconfig/\:ro -v /etc/fonts/\:/etc/fonts/\:ro -v /var/cache/fontconfig/\:/var/cache/fontconfig/\:ro -v /usr/share/bbb-libreoffice/speaker-notes/\:/opt/bbb-speaker-notes/\:ro --rm bbb-soffice sh -c timeout [0-9][0-9][0-9]s /bin/sh /opt/bbb-speaker-notes/convert-with-speaker-notes.sh [0-9][0-9][0-9]
EOF_OLD_RULES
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
    --after-install after-install.sh        \
    --before-remove before-remove.sh        \
    --after-remove after-remove.sh          \
    --deb-no-default-config-files           \
    --description "BigBlueButton setup for LibreOffice running in docker" \
    $DIRECTORIES \
    $OPTS
