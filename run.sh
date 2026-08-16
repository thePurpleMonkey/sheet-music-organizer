#!/bin/bash
. /srv/sheetmusicorganizer.com/set-env.sh
/srv/sheetmusicorganizer.com/sheet-music-organizer >> /var/log/sheet-music-organizer.log 2>&1
