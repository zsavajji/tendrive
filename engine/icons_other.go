//go:build !qnx

package main

// watchIcon and watchRecords have no PPS to watch off BB10, where the engine runs for tests.
func (e *engine) watchIcon(string) {}
func (e *engine) watchRecords()    {}
