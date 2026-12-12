# MSCS 621 Cloud Computing Project 3

This baseline imports the Go news search, tests and fixtures from Project 1 revision a8b33662c395073ddc51d0dadf82428f12f46545. The Project 1 application still uses its original structured input at this milestone.

## Jenkins baseline

Create a Pipeline job using **Pipeline script from SCM**, choose **Git**, and set the repository to https://github.com/labrecquew/cloudProject03.git, the branch to `*/main`, and the script path to `Jenkinsfile`. Use a Jenkins agent with Git and Go 1.27.1 on its PATH.

Select **Build Now** for the first checkout. Save the build number, start time, commit SHA, Go version, test result and archived executable. The Jenkinsfile registers polling after the first build. Push one phase at a time and record the console URL and commit SHA before pushing the next.

## Course credit

R. O. Topaloglu, “Project 1” and “Project 3,” MSCS 621 Cloud Computing, Marist University, Fall 2026.
