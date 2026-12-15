#!/bin/bash
# Writes /etc/sudoers.d/zzz-bbb-docker-libreoffice for the image the conversion runs in.
#
# The rule names that image exactly (the template has no wildcard in the image name), so it has
# to follow the image: bbb-libreoffice-image and bbb-libreoffice-docker both call this at install.
#   render-sudoers.sh                    install the rule for the name in the image-name file
#   render-sudoers.sh --image <image>... install the rule for each <image>
#   render-sudoers.sh --print <image>... print the rule for each <image> and change nothing
set -e
PATH="/usr/sbin:/usr/bin:/sbin:/bin"

here="$(dirname "$(readlink -f "$0")")"
template="$here/zzz-bbb-docker-libreoffice.template"
nameFile=/usr/share/bbb-libreoffice-image/image-name
target=/etc/sudoers.d/zzz-bbb-docker-libreoffice

# The rules of the template that run an image, once for each image name, then the other rules
render() {
	local name line
	for name in "$@"; do
		# repository[:tag]; the colon is the one character of it that sudoers needs escaped
		if ! [[ "$name" =~ ^[a-z0-9][a-z0-9._/-]*(:[A-Za-z0-9_][A-Za-z0-9._-]*)?$ ]]; then
			echo "Not an image name I can put in sudoers: $name" >&2
			exit 1
		fi
		while IFS= read -r line; do
			case "$line" in *@IMAGE@*) printf '%s\n' "${line//@IMAGE@/${name//:/\\:}}" ;; esac
		done < "$template"
	done
	while IFS= read -r line; do
		case "$line" in *@IMAGE@*) ;; *) printf '%s\n' "$line" ;; esac
	done < "$template"
}

if [ "${1:-}" = "--print" ]; then
	shift
	render "$@"
	exit 0
fi

if [ "${1:-}" = "--image" ]; then
	shift
	images=("$@")
elif [ -s "$nameFile" ]; then
	images=("$(head -n 1 "$nameFile")")
else
	echo "No image name yet ($nameFile): leaving $target as it is"
	exit 0
fi

# A name with a dot is not read by sudo, so a half-written file is never a rule
tmp="$target.tmp"
trap 'rm -f "$tmp"' EXIT
render "${images[@]}" > "$tmp"
chmod 0440 "$tmp"
chown root:root "$tmp" 2>/dev/null || true
visudo -c -f "$tmp" > /dev/null
mv -f "$tmp" "$target"
trap - EXIT
echo "Sudoers rule for ${images[*]} written to $target"

exit 0
