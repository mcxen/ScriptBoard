package mcpsvc

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
)

func TestSBACreateDefaultModule(t *testing.T) {
	out, err := (Server{}).createSBA(context.Background(), json.RawMessage(`{"manifest":{"id":"metric","name":"Metric","version":"1","presentation":{"windows":["home","detail"]}},"source":"export default {render(){return {big:42}}}"}`))
	if err != nil {
		t.Fatal(err)
	}
	var info sbaInspection
	if err = json.Unmarshal([]byte(out), &info); err != nil || info.Adapter != "sba" || !slices.Equal(info.Windows, []string{"home", "detail"}) {
		t.Fatalf("unexpected inspection: %+v %v", info, err)
	}
	_, err = (Server{}).createSBA(context.Background(), json.RawMessage(`{"manifest":{"id":"metric","name":"Metric","version":"1"},"source":"export default {"}`))
	if err == nil {
		t.Fatal("invalid source accepted")
	}
}
