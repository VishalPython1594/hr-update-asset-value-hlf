#!/usr/bin/env bash

cd ~/challenge/test-network

source ./scripts/setOrgPeerContext.sh 1

peer chaincode invoke -C mychannel -n assetcc \
-c '{"Args":["UpdateAssetValue","asset1","2000"]}'