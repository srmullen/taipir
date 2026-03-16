# NOTES

How can a task board be represented as a FSM? What are the entities that have their own state machines? 
1. The agents/actors of the system. States of the agent are about what it is working on or if it is idle.
2. The tasks themselves. The FSM of the task indicates which lane of the board it is on. This is the domain of taipir. taipir needs to validate the state of the FSM (no unlawful transitions/states)

Would it be better off to use something like n8n to manage dispatching tasks to agents?

Come up with a simple workflow of a couple agents working together.

Is it a mistake to have the tasks live as part of the repo?
A story is written on the main branch. 
There are two options that can happen.

1. The `main` branch is the source of truth. The developer agent updates the task lane to inprogress on the main branch and commits it to main. Then a new branch is checked out to develop the story, and the developer commits those changes on the new branch. The story is now ready for review. The developer checks out main and updates the lane to `review`. This requires at least three commits per story, two just for managing the task. It requires the developer to have to ability to push to main, or a different manager agent to handle moving the tasks around. Some task manager agent shouldn't have the ability to push code however. I'm not sure these issues can be reconciled.

2. The developer is assigned a task. They checkout a new branch and update the task lane to inprogress on that branch. When the task is complete they update the lane again to be `review` and push the branch. Some other service needs to be watching for pushes to the branch to know that it is ready for review, or the developer needs to notify an external service that it is ready for review. Either way an external service is needed, so notifications from the developer is a better option because it doesn't tie the system to a particular VCS.

This leads me to believe that it doesn't make sense to have the lane as an attribute in the task. I do still think that the tasks should exist in the repo because that seems the best way to make them easily accessible and editable by agents. Perhaps a separate file that lists the task lane. Maybe a task can have a field that indicates if it is complete or cancelled.

*Agents*
- Project Manager
  Writes the stories. Cares about the business use cases / what the business is trying to acheive.

  Initial state: idle
  Event: Recieves a set goals/outcomes to acheive.
  Then: Creates a tasks with acceptance criteria.

- Architect
  Creates the technical solution to the problem. Breaks stories into technical tasks to be implemented by developers.

- Developer
  Implements the tickets created by the architect. Writes unit tests for the stories.

- QA
  Creates e2e tests to verify that the use cases are satisfied. Runs the tests and confirms they all pass. If they do not pass return to the developer. If they do pass move the task to done.
