# Prototype images. From the repository root:
#   docker buildx bake -f labs/libreoffice-converter/docker-bake.hcl
variable "TAG" {
  default = "proto"
}

target "_common" {
  platforms = ["linux/amd64", "linux/arm64"]
}

target "libreoffice" {
  inherits   = ["_common"]
  context    = "labs/libreoffice-converter"
  dockerfile = "image/Dockerfile"
  tags       = ["lo-proto/libreoffice:${TAG}"]
}

target "converter" {
  inherits = ["_common"]
  context  = "labs/libreoffice-converter/service"
  contexts = {
    libreoffice  = "target:libreoffice"
    speaker-notes = "bbb-libreoffice/speaker-notes"
  }
  tags = ["lo-proto/converter:${TAG}"]
}

group "default" {
  targets = ["converter"]
}
