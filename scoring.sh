#!/usr/bin/env bash

cd ~/challenge/test-network

source ./scripts/setOrgPeerContext.sh 1
export FABRIC_CFG_PATH=${PWD}/configtx

echo "Creating asset..."

peer chaincode invoke -o localhost:7050 \
--ordererTLSHostnameOverride orderer.example.com \
--tls --cafile $ORDERER_CA \
-C mychannel -n assetcc \
--peerAddresses localhost:7051 --tlsRootCertFiles $PEER0_ORG1_CA \
--peerAddresses localhost:9051 --tlsRootCertFiles $PEER0_ORG2_CA \
-c '{"Args":["CreateAsset","asset1","Alice","1000"]}' > /dev/null 2>&1

sleep 4

echo "Updating asset value..."

peer chaincode invoke -o localhost:7050 \
--ordererTLSHostnameOverride orderer.example.com \
--tls --cafile $ORDERER_CA \
-C mychannel -n assetcc \
--peerAddresses localhost:7051 --tlsRootCertFiles $PEER0_ORG1_CA \
--peerAddresses localhost:9051 --tlsRootCertFiles $PEER0_ORG2_CA \
-c '{"Args":["UpdateAssetValue","asset1","2000"]}' > /dev/null 2>&1

sleep 4

echo "Querying asset..."

peer chaincode query -C mychannel -n assetcc \
-c '{"Args":["ReadAsset","asset1"]}' > result.txt

if grep -q "2000" result.txt; then
    echo "PASS"
    exit 0
else
    echo "FAIL"
    exit 1
fi