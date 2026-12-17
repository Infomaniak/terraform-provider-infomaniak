package mock

import (
	"fmt"
	"math/rand/v2"

	"terraform-provider-infomaniak/internal/apis/domain"
)

// Ensure that our client implements Api
var (
	_ domain.Api = (*Client)(nil)
)

type Client struct {
	zones   map[string]*domain.Zone
	records map[string]map[int64]*domain.Record
}

func New() *Client {
	return &Client{
		zones:   make(map[string]*domain.Zone),
		records: make(map[string]map[int64]*domain.Record),
	}
}

func (c *Client) GetZone(fqdn string) (*domain.Zone, error) {
	zone, ok := c.zones[fqdn]
	if !ok {
		return nil, fmt.Errorf("zone %s not found", fqdn)
	}

	return zone, nil
}

func (c *Client) CreateZone(fqdn string) (*domain.Zone, error) {
	if _, ok := c.zones[fqdn]; ok {
		return nil, fmt.Errorf("zone %s already exists", fqdn)
	}

	zone := &domain.Zone{
		ID:   rand.Int64(),
		FQDN: fqdn,
	}
	c.zones[fqdn] = zone

	return zone, nil
}

func (c *Client) DeleteZone(fqdn string) (bool, error) {
	if _, ok := c.zones[fqdn]; !ok {
		return false, fmt.Errorf("zone %s not found", fqdn)
	}

	delete(c.zones, fqdn)

	return true, nil
}

func (c *Client) GetRecord(zoneFqdn string, id int64) (*domain.Record, error) {
	records, ok := c.records[zoneFqdn]
	if !ok {
		return nil, fmt.Errorf("zone %s not found", zoneFqdn)
	}

	record, ok := records[id]
	if !ok {
		return nil, fmt.Errorf("record %d not found", id)
	}

	return record, nil
}

func (c *Client) CreateRecord(zoneFqdn, recordType, source, target string, ttl int64) (*domain.Record, error) {
	if _, ok := c.zones[zoneFqdn]; !ok {
		return nil, fmt.Errorf("zone %s not found", zoneFqdn)
	}

	if !domain.IsValidRecordType(recordType) {
		return nil, fmt.Errorf("invalid record type %s", recordType)
	}

	record := &domain.Record{
		ID:     rand.Int64(),
		Source: source,
		Type:   recordType,
		TTL:    ttl,
		Target: target,
	}

	if c.records[zoneFqdn] == nil {
		c.records[zoneFqdn] = make(map[int64]*domain.Record)
	}
	c.records[zoneFqdn][record.ID] = record

	return record, nil
}

func (c *Client) UpdateRecord(zoneFqdn string, id int64, recordType, source, target string, ttl int64) (*domain.Record, error) {
	record, err := c.GetRecord(zoneFqdn, id)
	if err != nil {
		return nil, err
	}

	record.Type = recordType
	record.Source = source
	record.Target = target
	record.TTL = ttl

	return record, nil
}

func (c *Client) DeleteRecord(zoneFqdn string, id int64) (bool, error) {
	if _, err := c.GetRecord(zoneFqdn, id); err != nil {
		return false, err
	}

	delete(c.records[zoneFqdn], id)

	return true, nil
}
