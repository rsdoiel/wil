package host

import (
	"context"
	"fmt"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// installPoll puts in the runtime's poll table the function gc_poll asks, now
// and then, whether to stop. It runs on the goroutine that runs the program,
// so nothing is shared with another.
func installPoll(ctx context.Context, rt wazero.Runtime, s *Session) error {
	const name = "wil-poll"
	poll := func(_ context.Context, _ api.Module, stack []uint64) {
		stack[0] = 0
		if s.watch != nil && s.watch.Err() != nil {
			stack[0] = 1
		}
	}
	_, err := rt.NewHostModuleBuilder(name).NewFunctionBuilder().
		WithGoModuleFunction(api.GoModuleFunc(poll), []api.ValueType{api.ValueTypeI64, api.ValueTypeI32}, []api.ValueType{api.ValueTypeI64}).
		Export("f0").Instantiate(ctx)
	if err == nil {
		_, err = rt.InstantiateWithConfig(ctx, glueInto(name, "poll_table", 1, 1, 0),
			wazero.NewModuleConfig().WithName(name+"-glue").WithStartFunctions())
	}
	if err != nil {
		return fmt.Errorf("loading the interrupt: %w", err)
	}
	return nil
}

/** Watch makes the programs run from now on stop, with error 27, once ctx is
 * done; nil watches nothing. It gives a function that puts back what was
 * watched before.
 *
 * Example:
 *   defer s.Watch(ctx)()
 */
func (s *Session) Watch(ctx context.Context) func() {
	was := s.watch
	s.watch = ctx
	return func() { s.watch = was }
}
