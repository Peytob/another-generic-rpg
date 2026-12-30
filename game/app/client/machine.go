package client

import "game/core/machine"

func (c *Client) buildMachine() machine.Machine {
	initState := machine.NewInitState()
	stoppedState := machine.NewStoppedState()

	inGameState := machine.NewInGameState(c.graphic, c.camera, c.session)
	resourcesLoadingState := machine.NewResourcesLoadingState(c.graphic.Loader())

	return machine.NewBuilder().
		BuildState(initState).
		Transition(machine.InitializedEvent, machine.ResourcesLoadingStateIdentifier).
		Build().
		BuildState(resourcesLoadingState).
		Transition(machine.ResourcesLoadedEvent, machine.InGameStateIdentifier).
		Build().
		BuildState(stoppedState).Build().
		BuildState(inGameState).Build().
		InitialState(initState.Identifier()).
		FinalStates(stoppedState.Identifier()).
		GlobalTransitions(machine.Transitions{
			machine.StoppedEvent: stoppedState.Identifier(),
		}).
		MustBuild()
}
