 # fsm 

## Background 

It's a library about state management in golang that trying to be not as
invading by providing abstraction of functions around the user custom state
rather than doing interface abstraction on the state itself.

The idea is to provide a functional flow and separates what abstraction around
flow and what the lifecycle that can be applied to state. Thus, user can express
their state without restriction or in any shape and we only control what is the
transition between each state and how to handle side effect for that transition.

So in this library rather than focusing in to "State" or "Event", we're much more 
focus on building a library or constraint about "Transition" between "State" given an "Event".
I'm trying to model a lot of constrained helper around how to design "Transition" to be 
much more typesafe while making the "State" and "Event" definition open to the user of the library.
My idea is that most library are focusing on "State" rather than "State" progression. 

And I'm thinking "State" progression can be modelled as "Process" or as a "Function". "State" also can be a
bit messy in term of lifecycle. "State" can be coming from "Input" progressions or loading things
from database or datastore and it might have different of lifecycle and in some cases can be shared
between multiple goroutine. So, I'm picking much more practical approach for designing fsm in this
library, is to focus modelling "Transition" between "State" itself rather than focusing on "State"
or "Event" itself. Thus, this library is much more "playground" of my personal cases experiencing
duplicating effort on designing state machine in multiple past companies over and over.
