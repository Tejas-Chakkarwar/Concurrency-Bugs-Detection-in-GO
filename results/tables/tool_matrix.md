| bug_id                                |   go_deadlock |   go_vet |   race_detector |   staticcheck |   timeout |
|:--------------------------------------|--------------:|---------:|----------------:|--------------:|----------:|
| deadlocks/channel_cycle               |             1 |        0 |               1 |             0 |         1 |
| deadlocks/channel_unbuffered_mismatch |             1 |        0 |               1 |             0 |         1 |
| deadlocks/cond_missed_signal          |             0 |        0 |               1 |             0 |         1 |
| deadlocks/lock_order_inversion        |             1 |        0 |               1 |             0 |         1 |
| deadlocks/rwmutex_upgrade             |             1 |        0 |               1 |             0 |         1 |
| leaks/blocked_receive                 |             0 |        0 |               0 |             0 |         0 |
| leaks/context_ignored                 |             0 |        0 |               0 |             0 |         0 |
| leaks/timer_not_stopped               |             0 |        0 |               0 |             0 |         0 |
| livelock/polite_yield                 |             0 |        0 |               0 |             0 |         0 |
| races/counter                         |             0 |        0 |               1 |             0 |         0 |
| races/double_check                    |             0 |        0 |               1 |             0 |         0 |
| races/map_access                      |             0 |        0 |               1 |             0 |         0 |
| races/slice_append                    |             0 |        0 |               1 |             0 |         0 |
| races/struct_field                    |             0 |        0 |               1 |             0 |         0 |
| races/visibility_flag                 |             0 |        0 |               1 |             0 |         0 |