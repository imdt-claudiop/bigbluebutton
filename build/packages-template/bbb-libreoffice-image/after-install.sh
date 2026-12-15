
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

# convert-local.sh reads the name from here; written only when the image is there, so a
# conversion never points at an image that is not loaded
printf '%s\n' "$IMAGE_NAME" > $DIR/image-name.tmp
chmod 0644 $DIR/image-name.tmp
mv -f $DIR/image-name.tmp $DIR/image-name

# The sudoers rule names the image exactly; render it for this image (the docker package does
# the same when it is installed or upgraded after this one)
if [ -x /usr/share/bbb-libreoffice-conversion/render-sudoers.sh ]; then
	/usr/share/bbb-libreoffice-conversion/render-sudoers.sh
fi

exit 0
