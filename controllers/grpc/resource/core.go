package resource

import (
	"RemoteDispatchService/storages/tables"
	"net/url"
	"time"

	"github.com/Zillaforge/remotedispatchserviceclient/pb"
)

// Method is implement all methods as pb.ModelCRUDControllerServer
type Method struct {
	// Embed UnsafeModelCRUDControllerServer to have mustEmbedUnimplementedModelCRUDControllerServer()
	pb.UnsafeResourceCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.ResourceCRUDControllerServer = (*Method)(nil)

func (m Method) storage2pb(input *tables.Resource) (output *pb.ResourceInfo) {
	return &pb.ResourceInfo{
		ID:          input.ID,
		Name:        input.Name,
		Description: input.Description,
		Extra:       input.Extra,
		Namespace:   input.Namespace,
		ProjectID:   input.ProjectID,
		Provider:    input.Provider,
		Scheme: func(uri string) string {
			if uri != "" {
				if uri, err := url.Parse(uri); err == nil {
					return uri.Scheme
				}
			}
			return ""
		}(input.URI),
		Status: input.Status,
		Type:   input.Type,
		URI:    input.URI,
		UserID: input.UserID,
		LastSyncAt: func(t *time.Time) *string {
			if t != nil {
				formatTime := (*t).UTC().Format(time.RFC3339)
				return &formatTime
			}
			return nil
		}(input.LastSyncAt),
		ExpiredAt: func(t *time.Time) *string {
			if t != nil {
				formatTime := (*t).UTC().Format(time.RFC3339)
				return &formatTime
			}
			return nil
		}(input.ExpiredAt),
		CreatedAt: input.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: input.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
