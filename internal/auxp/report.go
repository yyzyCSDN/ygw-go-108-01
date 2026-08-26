package auxp

import "fmt"

func OverloadMessage(id string, load float64) string {
	return fmt.Sprintf("辅机 %s 负荷 %.0f%% 超过限值", id, load*100)
}
