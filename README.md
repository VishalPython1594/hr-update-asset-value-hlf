# Update Asset Value in Hyperledger Fabric

## Problem

Implement the function:

UpdateAssetValue(assetID, newValue)

The function should update the value of an existing asset stored on the ledger.

## Available Functions

CreateAsset(id, owner, value)
ReadAsset(id)

## Example

CreateAsset("asset1", "Alice", "1000")

UpdateAssetValue("asset1", "2000")

ReadAsset("asset1")

Expected output:

{
 "ID":"asset1",
 "Owner":"Alice",
 "Value":"2000"
}