package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type SmartContract struct {
	contractapi.Contract
}

type Asset struct {
	ID    string `json:"ID"`
	Owner string `json:"Owner"`
	Value string `json:"Value"`
}

// CreateAsset creates a new asset in the ledger
func (s *SmartContract) CreateAsset(ctx contractapi.TransactionContextInterface, id string, owner string, value string) error {

	asset := Asset{
		ID:    id,
		Owner: owner,
		Value: value,
	}

	data, err := json.Marshal(asset)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, data)
}

// ReadAsset retrieves an asset from the ledger
func (s *SmartContract) ReadAsset(ctx contractapi.TransactionContextInterface, id string) (*Asset, error) {

	data, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, err
	}

	if data == nil {
		return nil, fmt.Errorf("asset does not exist")
	}

	var asset Asset
	err = json.Unmarshal(data, &asset)
	if err != nil {
		return nil, err
	}

	return &asset, nil
}

// UpdateAssetValue updates the value of an existing asset
func (s *SmartContract) UpdateAssetValue(ctx contractapi.TransactionContextInterface, id string, newValue string) error {

	// TODO:
	// 1. Fetch asset using ReadAsset
	// 2. If asset does not exist → return error
	// 3. Update the Value field
	// 4. Save updated asset using PutState

	return fmt.Errorf("not implemented")
}