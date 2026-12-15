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

# The sudoers rule names the image exactly: rule first, then the name convert-local.sh reads (the
# docker package ships the render helper and runs it again when it is configured after this one)
if [ -x /usr/share/bbb-libreoffice-conversion/render-sudoers.sh ]; then
	/usr/share/bbb-libreoffice-conversion/render-sudoers.sh --image "$IMAGE_NAME"
fi

# Written only when the image is there, so a conversion never points at an image that is not loaded
printf '%s\n' "$IMAGE_NAME" > $DIR/image-name.tmp
chmod 0644 $DIR/image-name.tmp
mv -f $DIR/image-name.tmp $DIR/image-name

# The image the layout before this package built under the name bbb-soffice is named by no rule
# and no script now. Only that name is removed, never an image id: the new image can share it
docker image rm bbb-soffice > /dev/null 2>&1 || true
# Same for the image of the previous version of this package
if [ -n "$OLD_NAME" ] && [ "$OLD_NAME" != "$IMAGE_NAME" ]; then
	docker image rm "$OLD_NAME" > /dev/null 2>&1 || true
fi

exit 0
