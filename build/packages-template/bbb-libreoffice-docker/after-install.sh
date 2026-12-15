#!/bin/bash -e

if ! which docker > /dev/null; then
	echo "#"
	echo "# Unable to install bbb-libreoffice-docker -- no docker available"
	echo "#"
	exit 0
fi

# The speaker notes scripts are mounted into the container, so only root may change them
chown -R root:root /usr/share/bbb-libreoffice/speaker-notes
chmod 0755 /usr/share/bbb-libreoffice/speaker-notes
chmod 0644 /usr/share/bbb-libreoffice/speaker-notes/*

chmod +x /usr/share/bbb-libreoffice-conversion/convert-cool.sh
chmod +x /usr/share/bbb-libreoffice-conversion/convert-local.sh
chmod +x /usr/share/bbb-libreoffice-conversion/convert-remote.sh


if [ ! -L /usr/share/bbb-libreoffice-conversion/convert.sh ]; then
	ln -s /usr/share/bbb-libreoffice-conversion/convert-local.sh /usr/share/bbb-libreoffice-conversion/convert.sh
fi

# The rule must name the image bbb-libreoffice-image loaded; it is rendered here too for the
# case where this package is installed or upgraded after the image package was configured
/usr/share/bbb-libreoffice-conversion/render-sudoers.sh

# The rules in force before the unpack (made by before-install.sh) are no longer needed once the rule
# follows an image name that is written
if [ -s /usr/share/bbb-libreoffice-image/image-name ]; then
	rm -f /etc/sudoers.d/zzz-bbb-docker-libreoffice-previous
fi

#for i in `seq 1 4` ; do
#
#	SOFFICE_WORK_DIR="/var/tmp/soffice_"`printf "%02d\n" ${i}`
#	mkdir -p $SOFFICE_WORK_DIR
#	chown bigbluebutton:bigbluebutton $SOFFICE_WORK_DIR
#
#        systemctl enable bbb-libreoffice@${i}
#        systemctl start bbb-libreoffice@${i}
#done

exit 0
