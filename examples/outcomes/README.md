# Outcomes

A small game that records why each thing in it happened. The recording is drawn as a tree, read back, and played again from its inputs alone. The tests ask for the routes: the orc struck because an enemy was near, the door opened by the kill that ended the quest.

```
varemara run examples/outcomes
varemara test examples/outcomes
varemara grows examples/outcomes World.Step
```

With the name of a file the program leaves its recording there, for the command that reads recordings:

```
varemara run examples/outcomes -- game.destiny
varemara destiny -counts game.destiny
varemara destiny -around Opened -before 1 game.destiny
```

`destiny.sh` does the two steps: it records the game and asks the recording for the counts of its routes and of the values under two keys.
