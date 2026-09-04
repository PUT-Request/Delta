package terminal

import (
	"math/rand"
	"strings"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/omarluq/librecode/internal/assistant"
	"github.com/omarluq/librecode/internal/transcript"
)

// Unhinged loading words — hardcoded, not configurable
var unhingedLoaderWords = []string{
	"Concatenating quantum flux capacitors",
	"Summoning digital eldritch horrors",
	"Herding async electrons",
	"Persuading the JIT compiler to believe in itself",
	"Warming up the cold starts",
	"Untangling spaghetti code",
	"Bribing the type system",
	"Convincing the garbage collector to take a day off",
	"Debugging the debugger",
	"Refactoring reality",
	"Deploying to production on a Friday",
	"Loading the loader that loads the loader",
	"Compiling vibes",
	"Initializing the initialization sequence",
	"Running the tests that test the tests",
	"Feeding the CI/CD pipeline",
	"Optimizing the optimizer",
	"Parallelizing the serial killer",
	"Batching the unbatches",
	"Caching the cache invalidator",
	"Polling the poll stopper",
	"Retrying the retry that retries retries",
	"Marshaling the marshals",
	"Unmarshaling the unmarshals",
	"Parsing the parse tree parser",
	"Lexing the lexer lexer",
	"Tokenizing the token token",
	"Serializing the serializer serializer",
	"Encrypting the encryption key",
	"Decrypting the decryption key",
	"Hashing the hash hash",
	"Signing the sign sign",
	"Verifying the verify verify",
	"Authenticating the authenticator",
	"Authorizing the authorization",
	"Allocating the allocator allocator",
	"Deallocating the deallocator",
	"Compacting the compactor compactor",
	"Defragmenting the fragment",
	"Reindexing the index indexer",
	"Vacuuming the vacuum vacuum",
	"Checkpointing the checkpoint",
	"Snapshotting the snapshot",
	"Rolling back the rollback",
	"Forwarding the forward forward",
	"Proxying the proxy proxy",
	"Tunneling the tunnel tunnel",
	"Bridging the bridge bridge",
	"Routing the route router",
	"Switching the switch switch",
	"Filtering the filter filter",
	"Mapping the map mapper",
	"Reducing the reduce reducer",
	"Folding the fold folder",
	"Unfolding the unfold unfold",
	"FlatMapping the flatmap flatmap",
	"Chaining the chain chain",
	"Sequencing the sequence sequencer",
	"Pipelining the pipeline pipeline",
	"Orchestrating the orchestrator",
	"Choreographing the choreographer",
	"Conducting the conductor conductor",
	"Directing the director director",
	"Producing the producer producer",
	"Consuming the consumer consumer",
	"Publishing the publisher publisher",
	"Subscribing the subscriber subscriber",
	"Broadcasting the broadcaster",
	"Multicasting the multicaster",
	"Unicasting the unicaster",
	"Anycasting the anycaster",
	"Multitenanting the multitenant",
	"Virtualizing the virtualizer",
	"Containerizing the containerizer",
	"Kubernetes the kubernetes",
	"Dockering the docker",
	"Podding the pod",
	"Nodeing the node",
	"Clustering the cluster cluster",
	"Sharding the shard shard",
	"Replicating the replicator",
	"Syncing the sync sync",
	"Asyncing the async async",
	"Threading the thread thread",
	"Coroutining the coroutine coroutine",
	"Gorouting the goroutine goroutine",
	"Channeling the channel channel",
	"Locking the lock lock",
	"Unlocking the unlock unlock",
	"Mutexing the mutex mutex",
	"Semaphoring the semaphore semaphore",
	"Signaling the signal signal",
	"Conditioning the condition condition",
	"Barriering the barrier barrier",
	"Futureing the future future",
	"Promising the promise promise",
	"Awaitinging the awaiter",
	"Yielding the yield yield",
	"Suspensing the suspender",
	"Resuming the resumer",
	"Freezing the freezer",
	"Thawing the thawer",
	"Hibernating the hibernator",
	"Waking the waker",
	"Sleeping the sleeper",
	"Dreaming the dreamer",
	"Waking the dreamer",
	"Lucid dreaming the lucid",
}

func (app *App) workingIndicator() string {
	return app.spinnerFrame() + " " + app.workingLoaderText()
}

func (app *App) spinnerFrame() string {
	frames := [...]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

	return frames[app.workFrame%len(frames)]
}

func (app *App) workingLoaderText() string {
	if app.compacting {
		return "Compacting context..."
	}

	if app.loaderWord != "" {
		return app.loaderWord
	}

	return unhingedLoaderWords[rand.Intn(len(unhingedLoaderWords))]
}

func (app *App) workingIndicatorStyle() tcell.Style {
	return tcell.StyleDefault.Foreground(app.workingShimmerBaseColor()).Bold(true)
}

func (app *App) workingShimmerBaseColor() tcell.Color {
	if app.compacting {
		return compactingShimmerBaseColor()
	}

	return defaultWorkingShimmerBaseColor()
}

func defaultWorkingShimmerBaseColor() tcell.Color {
	return hexColorFromString("#4f6f6a")
}

func defaultWorkingShimmerBrightColor() tcell.Color {
	return hexColorFromString("#c7fff6")
}

func compactingShimmerBaseColor() tcell.Color {
	return hexColorFromString("#6f5fa8")
}

func compactingShimmerBrightColor() tcell.Color {
	return hexColorFromString("#f2d5ff")
}

func (app *App) workingShimmerPosition(contentWidth int) int {
	if contentWidth <= 1 {
		return 0
	}

	if app.workStartedAt.IsZero() {
		return app.workFrame % contentWidth
	}

	elapsed := time.Since(app.workStartedAt) % loaderShimmerSweepDuration
	progress := float64(elapsed) / float64(loaderShimmerSweepDuration)

	return min(contentWidth-1, int(progress*float64(contentWidth)))
}

type workingShimmerPalette struct {
	base   tcell.Color
	bright tcell.Color
	trail1 tcell.Color
	trail2 tcell.Color
	trail3 tcell.Color
}

func defaultWorkingShimmerPalette() workingShimmerPalette {
	return workingShimmerPalette{
		base:   defaultWorkingShimmerBaseColor(),
		bright: defaultWorkingShimmerBrightColor(),
		trail1: hexColorFromString("#a8f2e9"),
		trail2: hexColorFromString("#86d8d0"),
		trail3: hexColorFromString("#6aaea8"),
	}
}

func compactingShimmerPalette() workingShimmerPalette {
	return workingShimmerPalette{
		base:   compactingShimmerBaseColor(),
		bright: compactingShimmerBrightColor(),
		trail1: hexColorFromString("#e9c6ff"),
		trail2: hexColorFromString("#cfa0e8"),
		trail3: hexColorFromString("#a77ac0"),
	}
}

func (app *App) workingShimmerPalette() workingShimmerPalette {
	if app.compacting {
		return compactingShimmerPalette()
	}

	return defaultWorkingShimmerPalette()
}

func workingShimmerColor(position, column, contentWidth int, palette workingShimmerPalette) tcell.Color {
	if contentWidth <= 0 || column < 0 || column >= contentWidth {
		return palette.base
	}

	distanceBehindHead := position - column

	switch distanceBehindHead {
	case 0:
		return palette.bright
	case 1:
		return palette.trail1
	case compactStageNear:
		return palette.trail2
	case compactStageFar:
		return palette.trail3
	default:
		return palette.base
	}
}

func formatToolEventForUI(event *assistant.ToolEvent) string {
	if event == nil {
		return transcript.FormatToolEventDisplay(nil)
	}

	return transcript.FormatToolEventDisplay(&transcript.ToolEvent{
		CallID:        event.CallID,
		ParentCallID:  event.ParentCallID,
		Sequence:      event.Sequence,
		Name:          event.Name,
		ArgumentsJSON: event.ArgumentsJSON,
		DetailsJSON:   event.DetailsJSON,
		Result:        event.Result,
		Error:         event.Error,
		IsError:       event.IsError,
	})
}

// ensure strings is imported
var _ = strings.TrimSpace
