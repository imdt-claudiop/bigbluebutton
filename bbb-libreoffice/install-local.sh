#!/bin/bash
if [ "$EUID" -ne 0 ]; then
	echo "Please run this script as root ( or with sudo )" ;
	exit 1;
fi;

cd "$(dirname "$0")"

DOCKER_CHECK=`docker --version &> /dev/null && echo 1 || echo 0`

if [ "$DOCKER_CHECK"  = "0" ]; then
	echo "Docker not found";
	apt update;
	apt install apt-transport-https ca-certificates curl software-properties-common
	curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo apt-key add -
	add-apt-repository "deb [arch=amd64] https://download.docker.com/linux/ubuntu focal stable"
	apt update
	apt install docker-ce -y
	systemctl enable docker
	systemctl start docker
	systemctl status docker
else
	echo "Docker already installed";
fi

# The image of docker/Dockerfile (name, tag and digest), pulled once and named bbb-soffice:<tag>;
# without the packages there is no tar to load it again after "docker image prune -a"
IMAGE_REF=$(head -n 1 docker/Dockerfile | cut -d ' ' -f 2)
IMAGE_NAME="bbb-soffice:$(echo "${IMAGE_REF%@*}" | cut -d : -f 2)"
IMAGE_CHECK=`docker image inspect "$IMAGE_NAME" &> /dev/null && echo 1 || echo 0`
if [ "$IMAGE_CHECK"  = "0" ]; then
	echo "Docker image doesn't exists, pulling"
	docker pull "$IMAGE_REF" && docker tag "$IMAGE_REF" "$IMAGE_NAME" || { echo "Unable to pull $IMAGE_REF, nothing was changed"; exit 1; }
else
	echo "Docker image already exists";
fi
install -d -m 0755 /usr/share/bbb-libreoffice-image
echo "$IMAGE_NAME" > /usr/share/bbb-libreoffice-image/image-name
# The image an earlier version of this script built under the name bbb-soffice is named by no rule now;
# only that name is removed, never an image id, because the new image can share it
docker image rm bbb-soffice > /dev/null 2>&1 || true

# Mounted read-only into the LibreOffice container by convert-local.sh to save speaker notes;
# always installed, so an upgrade replaces them
echo "Installing speaker notes scripts"
install -d -m 0755 /usr/share/bbb-libreoffice/speaker-notes
install -m 0644 speaker-notes/speaker-notes.py speaker-notes/convert-with-speaker-notes.sh /usr/share/bbb-libreoffice/speaker-notes/
chown -R root:root /usr/share/bbb-libreoffice/speaker-notes

# Always installed, so the scripts and the sudoers rule below come from the same checkout
echo "Installing the conversion scripts"
install -Dm755 assets/convert-local.sh /usr/share/bbb-libreoffice-conversion/convert.sh
# convert-cool.sh holds the HOST an administrator edits: an existing one stays, and only convert.sh has to match the sudoers rule
[ -e /usr/share/bbb-libreoffice-conversion/convert-cool.sh ] || install -Dm755 assets/convert-cool.sh /usr/share/bbb-libreoffice-conversion/convert-cool.sh
chown -R root /usr/share/bbb-libreoffice-conversion/

echo "Installing the sudoers file for $IMAGE_NAME"
install -Dm755 assets/render-sudoers.sh /usr/share/bbb-libreoffice-conversion/render-sudoers.sh
install -Dm644 assets/zzz-bbb-docker-libreoffice.template /usr/share/bbb-libreoffice-conversion/zzz-bbb-docker-libreoffice.template
/usr/share/bbb-libreoffice-conversion/render-sudoers.sh

aptInstalledList=$(apt list --installed 2>&1)
fontInstalled=0

for font in fonts-arkpandora fonts-crosextra-carlito fonts-crosextra-caladea fonts-noto fonts-noto-cjk fonts-liberation fonts-arkpandora
do
	if [[ $(echo $aptInstalledList | grep $font | wc -l) = "0" ]]; then
		echo "Font $font doesn't exists, installing"
		apt-get install -y --no-install-recommends $font
		fontInstalled=1
	else
		echo "Font $font already installed"
	fi
done

if [ $fontInstalled = "1" ]; then
	dpkg-reconfigure fontconfig && fc-cache -f -s -v
fi
