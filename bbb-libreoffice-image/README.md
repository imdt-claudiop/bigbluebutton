# bbb-libreoffice-image

Source slot of the `bbb-libreoffice-image` package: the Docker image the LibreOffice conversion
runs in, saved as a tar and shipped inside the deb. A server installs the image from the apt
repository and never pulls it from Docker Hub.

The image to ship is the one the first line of `bbb-libreoffice/docker/Dockerfile` pins (name, tag
and digest), and its id is recorded in `bbb-libreoffice/docker/image.id`. The package build refuses a
tar that does not hold exactly that image.

The CI workflow puts the tar here before the package build. To build the package by hand
(`build/setup.sh bbb-libreoffice-image`), put it here yourself, from the root of the repository:

```
REF=$(head -n 1 bbb-libreoffice/docker/Dockerfile | cut -d ' ' -f 2)
TAG=$(echo "${REF%@*}" | cut -d : -f 2)
docker pull "$REF"
docker tag "$REF" "bbb-soffice:$TAG"
docker save "bbb-soffice:$TAG" -o bbb-libreoffice-image/bbb-soffice.tar
```

The tar is not committed (`.gitignore`).
