#!/bin/bash -ex

TARGET=`basename $(pwd)`

PACKAGE=$(echo $TARGET | cut -d'_' -f1)
DISTRO=$(echo $TARGET | cut -d'_' -f3)

# The image is the one the Dockerfile of bbb-libreoffice pins; the package version is the
# LibreOffice version of the image tag plus the build number kept in image.id (26.8.3.1-bbb.1), not
# the version of BigBlueButton, so a build of the same image always gives the same version
DOCKERFILE=bbb-libreoffice/docker/Dockerfile
REF=$(head -n 1 $DOCKERFILE | cut -d ' ' -f 2)
TAG=$(echo "${REF%@*}" | cut -d : -f 2)
IMAGE_NAME="bbb-soffice:$TAG"
IMAGE_ID=$(grep '^sha256:' bbb-libreoffice/docker/image.id | head -n 1)
IMAGE_BUILD=$(sed -n 's/^build=\([0-9][0-9]*\)$/\1/p' bbb-libreoffice/docker/image.id | head -n 1)
if [ -z "$IMAGE_BUILD" ]; then
  echo "bbb-libreoffice/docker/image.id has no build=<number> line" >&2
  exit 1
fi
IMAGE_VERSION="${TAG%%-*}-bbb.$IMAGE_BUILD"
SOURCE_DATE_EPOCH=$(date -u -d "$(echo "${TAG#*-}" | sed 's/^\(....\)\(..\)\(..\)-\(..\)\(..\)\(..\)$/\1-\2-\3 \4:\5:\6/')" +%s)
export SOURCE_DATE_EPOCH

TAR=bbb-libreoffice-image/bbb-soffice.tar
if [ ! -f $TAR ]; then
  cat >&2 <<HERE
The image tar $TAR is missing. Save the image the Dockerfile pins, from the root of the repository:

  docker pull $REF
  docker tag $REF $IMAGE_NAME
  docker save $IMAGE_NAME -o bbb-libreoffice-image/bbb-soffice.tar
HERE
  exit 1
fi

# The id of the saved image is the digest of its config, the same in every Docker storage format
SAVED_CONFIG=$(tar -xOf $TAR manifest.json | jq -r 'if length == 1 then .[0].Config else "more than one image in the tar" end')
SAVED_ID="sha256:$(basename "$SAVED_CONFIG" .json)"
SAVED_TAG=$(tar -xOf $TAR manifest.json | jq -r '.[0].RepoTags | join(" ")')
if [ "$SAVED_ID" != "$IMAGE_ID" ]; then
  echo "The image in $TAR has id $SAVED_ID, but bbb-libreoffice/docker/image.id says $IMAGE_ID." >&2
  echo "If the FROM line of $DOCKERFILE changed, update image.id (instructions at its top); otherwise save the image again." >&2
  exit 1
fi
if [ "$SAVED_TAG" != "$IMAGE_NAME" ]; then
  echo "The image in $TAR is tagged '$SAVED_TAG', expected '$IMAGE_NAME' (docker tag, then docker save that name)." >&2
  exit 1
fi

# docker save writes the time it ran on the directories of the tar, so two saves of the same image
# differ in those bytes. The tar is written again from its own files, in name order, owned by root
# and with the time of the image tag on every entry, which does not change what docker load reads
DIR=/usr/share/bbb-libreoffice-image
mkdir -p staging$DIR
mkdir tar-files
tar -xf $TAR -C tar-files
( cd tar-files && find . -mindepth 1 | LC_ALL=C sort | sed 's|^\./||' > ../tar-list \
  && tar --no-recursion --format=gnu --owner=0 --group=0 --numeric-owner --mtime="@$SOURCE_DATE_EPOCH" \
         -cf ../bbb-soffice.tar -T ../tar-list )
install -m 0644 bbb-soffice.tar staging$DIR/bbb-soffice.tar
# What after-install.sh needs: the name to give the image and to write for convert-local.sh
printf 'IMAGE_NAME=%s\nIMAGE_ID=%s\n' "$IMAGE_NAME" "$IMAGE_ID" > staging$DIR/image.meta
chmod 0644 staging$DIR/image.meta

# Same bytes for the same input: fixed times, root owner, sorted file list
find staging -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
chmod 0755 staging/usr staging/usr/share staging$DIR

##

. ./opts-$DISTRO.sh

fpm -s dir -C ./staging -n $PACKAGE \
    --version $IMAGE_VERSION --epoch $EPOCH \
    --after-install after-install.sh        \
    --after-remove after-remove.sh          \
    --directories $DIR                      \
    --deb-user root --deb-group root        \
    --description "Docker image of the LibreOffice used to convert presentations (BigBlueButton)" \
    $OPTS
