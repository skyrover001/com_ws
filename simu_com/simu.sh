#!/bin/bash
# /usr/local/bin/vtty-proxy.sh

# step1:Simulated serial port pair
socat -d -d PTY,link=/tmp/vtty1,raw,echo=0 PTY,link=/tmp/vtty2,raw,echo=0 &
sleep 1

# step2:Maped com1 to tcp port e.g. 8090
socat -d -d TCP-LISTEN:8090,reuseaddr,fork FILE:/tmp/vtty1,b115200,raw,echo=0,crnl &

# step3:Attached com2 to shell pty
socat -d -d FILE:/tmp/vtty2,b115200,raw,echo=0,crnl EXEC:"/bin/bash -li",pty,stderr,setsid,sigint,sane
