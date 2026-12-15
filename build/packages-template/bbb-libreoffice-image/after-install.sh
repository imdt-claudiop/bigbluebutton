#!/bin/bash
DIR=/usr/share/bbb-libreoffice-image
. $DIR/image.meta

if ! which docker > /dev/null; then
	echo "#"
	echo "# Unable to load the LibreOffice image -- no docker available"
	echo "#"
	exit 0
fi

# The tag carries the image tag of Docker Hub, and image.id fixed the content at build time,
# so an image present under this name is this image
if ! docker image inspect "$IMAGE_NAME" > /dev/null 2>&1; then
	echo "#"
	echo "# Loading the LibreOffice docker image $IMAGE_NAME"
	echo "#"
	docker load -i $DIR/bbb-soffice.tar
	docker image inspect "$IMAGE_NAME" > /dev/null
fi

# The name of the image this one replaces, to free its disk once nothing points at it
OLD_NAME=$(head -n 1 $DIR/image-name 2>/dev/null || true)

# The sudoers rule names the image exactly. Until image-name names the new image, convert-local.sh runs
# the image it names now (or bbb-soffice, when the file is not there yet), so the rule allows that name
# too for this moment, and is narrowed to the new image once the name is written below. The docker
# package ships the render helper and runs it again when it is configured after this one
if [ -x /usr/share/bbb-libreoffice-conversion/render-sudoers.sh ]; then
	CURRENT_NAME="${OLD_NAME:-bbb-soffice}"
	if [ "$CURRENT_NAME" = "$IMAGE_NAME" ]; then
		/usr/share/bbb-libreoffice-conversion/render-sudoers.sh --image "$IMAGE_NAME"
	else
		/usr/share/bbb-libreoffice-conversion/render-sudoers.sh --image "$IMAGE_NAME" "$CURRENT_NAME"
	fi
fi

# Written only when the image is there, so a conversion never points at an image that is not loaded
printf '%s\n' "$IMAGE_NAME" > $DIR/image-name.tmp
chmod 0644 $DIR/image-name.tmp
mv -f $DIR/image-name.tmp $DIR/image-name

# bbb-web starts the converter as convert.sh (a link to convert-local.sh), others call convert-local.sh,
# so both names are looked for.
# A conversion that read the previous name before the line above still runs with it, and needs the rule
# and the image of that name until it ends. Conversions that start from now on read the new name, which
# the rule allows. Wait for the ones running now, at most 70 s, before narrowing the rule and removing the
# old image. The wait never fails the package
RUNNING=$(pgrep -f '/usr/share/bbb-libreoffice-conversion/convert(-local)?\.sh' 2> /dev/null || true)
if [ -n "$RUNNING" ]; then
	for _ in $(seq 1 70); do
		ALIVE=
		for pid in $RUNNING; do
			[ -d "/proc/$pid" ] && ALIVE=1
		done
		[ -z "$ALIVE" ] && break
		sleep 1
	done
fi

if [ -x /usr/share/bbb-libreoffice-conversion/render-sudoers.sh ]; then
	/usr/share/bbb-libreoffice-conversion/render-sudoers.sh --image "$IMAGE_NAME"
fi

# The copy of the rules in force before the unpack of bbb-libreoffice-docker (made by its before-install.sh)
# covered the old name until now
rm -f /etc/sudoers.d/zzz-bbb-docker-libreoffice-previous

# Removes an image by name, never by id: the new image can share the id. A conversion that started
# before the switch can still be running on the old image, and the classic Docker image store then
# refuses with "container ... is using its referenced image". The scripts and the rule already point
# at the new image, so those containers end by themselves within the conversion timeout: wait for
# them, at most 70 s, and retry once. A failure never fails the package
remove_image() {
	docker image rm "$1" > /dev/null 2>&1 && return 0
	for _ in $(seq 1 70); do
		[ -z "$(docker ps -aq --filter "ancestor=$1" 2> /dev/null)" ] && break
		sleep 1
	done
	docker image rm "$1" > /dev/null 2>&1 || true
}

# The image the layout before this package built under the name bbb-soffice is named by no rule
# and no script now
# (only when the new conversion scripts are there: the layout before this package still runs it)
if [ -x /usr/share/bbb-libreoffice-conversion/render-sudoers.sh ]; then
	remove_image bbb-soffice
fi
# Same for the image of the previous version of this package
if [ -n "$OLD_NAME" ] && [ "$OLD_NAME" != "$IMAGE_NAME" ]; then
	remove_image "$OLD_NAME"
fi

exit 0
