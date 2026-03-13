package main

import (
	"encoding/json"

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

func (s *SmartContract) CreateAsset(ctx contractapi.TransactionContextInterface, id string, owner string, value string) error {

	asset := Asset{
		ID:    id,
		Owner: owner,
		Value: value,
	}

	data, _ := json.Marshal(asset)

	return ctx.GetStub().PutState(id, data)
}

func (s *SmartContract) ReadAsset(ctx contractapi.TransactionContextInterface, id string) (*Asset, error) {

	data, err := ctx.GetStub().GetState(id)

	if err != nil || data == nil {
		return nil, err
	}

	var asset Asset
	_ = json.Unmarshal(data, &asset)

	return &asset, nil
}

func (s *SmartContract) UpdateAssetValue(ctx contractapi.TransactionContextInterface, id string, newValue string) error {

	asset, err := s.ReadAsset(ctx, id)

	if err != nil {
		return err
	}

	asset.Value = newValue

	data, _ := json.Marshal(asset)

	return ctx.GetStub().PutState(id, data)
}