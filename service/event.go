package service

import (
	"hmi_plc_borrow_return_backend/entity"
)

type EventService struct{}

func (service *EventService) FindEventList(event entity.Event) ([]entity.Event, error) {
	eventList, error := event.FindEventListByDeviceTypeAndDeviceId()
	for index, event := range eventList {
		switch event.ActionId {
		case 1:
			event.ActionName = "新增"
			var history entity.DeviceHistory 
			history.EventId = event.Id
			history, _ = history.FindDeviceHistoryByEventId()
			event.History = history
		case 2:
			event.ActionName = "更新"
			var history entity.DeviceHistory 
			history.EventId = event.Id
			history, _ = history.FindDeviceHistoryByEventId()
			event.History = history
		case 3:
			event.ActionName = "刪除"
		case 4:
			event.ActionName = "借用"
		case 5:
			event.ActionName = "歸還"
		default:
			event.ActionName = ""
		}
		event.ActionTime = event.CreatedTime.Format("2006-01-02 15:04:05")
		eventList[index] = event
	}

	return eventList, error
}
