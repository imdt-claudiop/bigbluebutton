#!/bin/bash
set -e
set -u
PATH="/bin/:/usr/bin/"
# Seconds since the script started; bbb-web kills it when the timeout (param 4) runs out
SECONDS=0

# Conversion of office files to Pdf using the local docker image of bbb-libreoffice-image

# This script receives three params
# Param 1: Input office file path (e.g. "/tmp/test.odt")
# Param 2: Output pdf file path (e.g. "/tmp/test.pdf")
# Param 3: Output format (pdf default)
# Param 4: Timeout (secs) (optional)
# Param 5: Speaker notes output directory (optional, PDF output only). When set,
#          the same LibreOffice run that creates the PDF also saves the notes
#          of every visible slide as <dir>/slide-N.txt. The scripts for that run
#          are mounted read-only from /usr/share/bbb-libreoffice/speaker-notes/,
#          so the image needs nothing besides LibreOffice. That run stops early
#          enough to leave time for copying the PDF: notes that take too long
#          are dropped, and the PDF is still delivered

if (( $# == 0 )); then
	echo "Missing parameter 1 (Input office file path)";
	exit 1
elif (( $# == 1 )); then
	echo "Missing parameter 2 (Output pdf file path)";
	exit 1
fi;


#The image to run: bbb-libreoffice-image writes its name once the image is loaded. Without that
#file (an upgrade from the layout where bbb-libreoffice-docker built the image) it is bbb-soffice
imageName=bbb-soffice
if [ -r /usr/share/bbb-libreoffice-image/image-name ]
then
	imageName="$(head -n 1 /usr/share/bbb-libreoffice-image/image-name)"
fi
imageTar=/usr/share/bbb-libreoffice-image/bbb-soffice.tar

#Runs the container, which is never pulled from a registry. When Docker no longer has the image
#(docker image prune -a, #19007) docker run exits with 125: the image is loaded again from the
#file the package left and the container runs once more
dockerRun()
{
	local rc=0
	sudo /usr/bin/docker run "$@" || rc=$?
	if (( rc == 125 )) && [ -f "$imageTar" ]
	then
		sudo /usr/bin/docker load -i "$imageTar" > /dev/null || return $?
		rc=0
		sudo /usr/bin/docker run "$@" || rc=$?
	fi
	return $rc
}

#Create tmp dir for conversion
mkdir -p "/tmp/bbb-soffice-$(whoami)/"
tempDir="$(mktemp -d -p /tmp/bbb-soffice-$(whoami)/)"
trap 'rm -fr "$tempDir"' EXIT

source="$1"
dest="$2"

#If output format is missing, define PDF
convertTo="${3:-pdf}"
convertToParam="--convert-to $convertTo"

#If timeout is missing, define 60
timeoutSecs="${4:-60}"
#Truncate timeout to max 3 digits (as expected by sudoers)
timeoutSecs="${timeoutSecs:0:3}"

#If output is html, include param --writer to avoid blank page
if [ ${1: -5} == ".html" ]
then
	convertToParam="$convertToParam --writer"
fi

#If the speaker notes directory is missing, do not save notes
speakerNotesDest="${5:-}"

cp "${source}" "$tempDir/file"
plainTimeoutSecs=$timeoutSecs
notesRun=0
if [ -n "$speakerNotesDest" ] && [ "$convertTo" == "pdf" ]
then
	#The run that writes the PDF gets the whole budget the caller still has, as a conversion
	#without notes would, keeping 2s to copy the PDF and notes. Only reading the notes is
	#time-boxed: it stops at half of the timeout, drops the notes and keeps the PDF
	notesTimeoutSecs=$(( timeoutSecs - SECONDS - 2 ))
	notesDeadlineSecs=$(( timeoutSecs / 2 ))
	notesRun=1
	#A failure here falls back to the plain conversion below
	(( notesTimeoutSecs > 0 )) && dockerRun --rm --pull=never --memory=1g --memory-swap=1g --network none --env="HOME=/tmp/" -w /tmp/ --user=$(printf %05d `id -u`) -v "$tempDir/":/data/ -v /usr/share/fonts/:/usr/share/fonts/:ro -v /usr/share/fontconfig/:/usr/share/fontconfig/:ro -v /etc/fonts/:/etc/fonts/:ro -v /var/cache/fontconfig/:/var/cache/fontconfig/:ro -v /usr/share/bbb-libreoffice/speaker-notes/:/opt/bbb-speaker-notes/:ro --rm "$imageName" sh -c "timeout $(printf %03d $notesTimeoutSecs)s /bin/sh /opt/bbb-speaker-notes/convert-with-speaker-notes.sh $(printf %03d $notesDeadlineSecs)" || true
	plainTimeoutSecs=$(( timeoutSecs - SECONDS - 2 ))
fi
#The PDF of the notes run is used whenever it was written, even if reading the notes failed
if [ ! -f "$tempDir/file.$convertTo" ]
then
	rm -rf "$tempDir/speakernotes"
	#Only a notes run that failed early leaves time for the plain conversion; one that used the
	#whole budget ends here, as a conversion without notes that does not fit would
	if (( notesRun == 1 && plainTimeoutSecs < 10 ))
	then
		echo "Not enough time left for the plain conversion"
		exit 1
	fi
	dockerRun --rm --pull=never --memory=1g --memory-swap=1g --network none --env="HOME=/tmp/" -w /tmp/ --user=$(printf %05d `id -u`) -v "$tempDir/":/data/ -v /usr/share/fonts/:/usr/share/fonts/:ro -v /usr/share/fontconfig/:/usr/share/fontconfig/:ro -v /etc/fonts/:/etc/fonts/:ro -v /var/cache/fontconfig/:/var/cache/fontconfig/:ro --rm "$imageName" sh -c "timeout $(printf %03d $plainTimeoutSecs)s /usr/bin/soffice -env:UserInstallation=file:///tmp/ $convertToParam --outdir /data /data/file"
fi
cp "$tempDir/file.$convertTo" "${dest}"
#Notes are copied only when every slide was saved; a failure here keeps the PDF
if [ -n "$speakerNotesDest" ] && [ -f "$tempDir/speakernotes/.complete" ]
then
	rm -f "$tempDir/speakernotes/.complete"
	rm -rf "$speakerNotesDest"
	mkdir -p "$speakerNotesDest" && cp -r "$tempDir/speakernotes/." "$speakerNotesDest/" || rm -rf "$speakerNotesDest"
fi
exit 0
