package problems

import "errors"

// Goto Escape - State machine with 3 states
// States: START -> PROCESS -> END
// Transition rules:
//   - START: if x < 0, goto ERROR; if x == 0, goto END; else goto PROCESS
//   - PROCESS: always goto END  
//   - END: always goto done
//   - ERROR: goto done

func StateMachine(x int) (string, error) {
    state := "START"
    
    if x < 0 {
        goto ERROR
    }
    
    if x == 0 {
        goto END
    }
    
    goto PROCESS
    
ERROR:
    state = "ERROR"
    goto done
    
PROCESS:
    state = "PROCESS"
    goto END
    
END:
    state = "END"
    goto done
    
done:
    if state == "ERROR" {
        return state, errors.New("negative input not allowed")
    }
    return state, nil
}
