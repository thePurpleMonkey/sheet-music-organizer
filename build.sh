. ./set-env.sh

BINARY_NAME=sheet-music-organizer
INSTALL_DIR=/srv/sheetmusicorganizer.com

echo "Building binary..."
go build -o $BINARY_NAME -ldflags="-linkmode=internal -extld=none" .
if [ $? -ne 0 ]; then
	echo Build failed.
	exit 1
fi

echo "Changing group identity..."
chgrp sheetmusicorganizer $INSTALL_DIR/$BINARY_NAME

echo "Restarting service..."
sudo systemctl restart smo

echo "Done!"
