package logging_test

import (
	"github.com/andywang2011/go-logging"
)

// Context-scoped logging: request_id plus v1-v3 dimensions travel on the
// context. The output carries a timestamp, so the example is compiled but its
// output is not asserted.
func ExampleFromContext() {
	if err := logging.SetupFromConfig(logging.Config{
		Output:    logging.OutputFmt,
		AsyncSync: true,
	}); err != nil {
		panic(err)
	}
	defer logging.Close()

	ctx := logging.NewContext("req-1", "order", "POST /orders", "create")
	log := logging.FromContext(ctx)
	log.Info("order accepted", map[string]int{"order_id": 42}, nil)
}
