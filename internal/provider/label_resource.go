package provider

import (
	"context"
	"errors"

	freshrss "github.com/daeho-ro/freshrss-go-sdk"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*labelResource)(nil)
	_ resource.ResourceWithConfigure   = (*labelResource)(nil)
	_ resource.ResourceWithImportState = (*labelResource)(nil)
)

type labelResource struct {
	client *freshrss.Client
}

type labelModel struct {
	Name types.String `tfsdk:"name"`
}

func NewLabelResource() resource.Resource {
	return &labelResource{}
}

func (r *labelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_label"
}

func (r *labelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "이름으로 FreshRSS 사용자 라벨을 관리합니다. 라벨을 삭제하면 해당 라벨을 붙인 모든 글에서도 라벨이 사라집니다.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: "FreshRSS 라벨의 정확한 이름입니다.",
				Validators:  []validator.String{freshRSSNameValidator{}},
			},
		},
	}
}

func (r *labelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = readerClient(req.ProviderData, &resp.Diagnostics)
}

func (r *labelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.CreateLabel(ctx, plan.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Could not create the label", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *labelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state labelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.GetLabel(ctx, state.Name.ValueString())
	if errors.Is(err, freshrss.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read the label", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *labelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	from, to := state.Name.ValueString(), plan.Name.ValueString()
	if from != to {
		if err := r.client.RenameLabel(ctx, from, to); err != nil {
			resp.Diagnostics.AddError("Could not rename the label", err.Error())
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *labelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state labelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteLabel(ctx, state.Name.ValueString()); err != nil && !errors.Is(err, freshrss.ErrNotFound) {
		resp.Diagnostics.AddError("Could not delete the label", err.Error())
	}
}

func (r *labelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if err := freshrss.ValidateName(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid label import name", err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

type freshRSSNameValidator struct{}

func (freshRSSNameValidator) Description(context.Context) string {
	return "FreshRSS 이름은 비워 둘 수 없으며 앞뒤에 공백을 넣을 수 없습니다. 특수 문자를 이스케이프한 후의 길이가 191바이트 이하여야 합니다."
}

func (v freshRSSNameValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (freshRSSNameValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if err := freshrss.ValidateName(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid FreshRSS name", err.Error())
	}
}
