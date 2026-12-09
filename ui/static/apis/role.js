const rolePermissionRevision = Vue.ref(0);

const roleApi = {
    Permissions(){
        void rolePermissionRevision.value;
        const stored = Storage.GetItem("roles");
        if (!stored) return [];
        try {
            const roles = JSON.parse(stored);
            if (Array.isArray(roles)) return roles.filter(Number.isInteger);
        } catch (_) {}
        // Read existing comma-separated browser storage until the next session refresh.
        return String(stored).split(",").filter(value => value.trim() !== "")
            .map(Number).filter(Number.isInteger);
    },
    HasPermission(id){
        void rolePermissionRevision.value;
        return Storage.GetItem("isRoot") === "1" || this.Permissions().includes(id);
    },
    SetSession(session){
        Storage.SetItem("roles", JSON.stringify(session.roles || []));
        Storage.SetItem("isRoot", session.isRoot === true ? "1" : "0");
        rolePermissionRevision.value++;
    },
    async RefreshSession(){
        try {
            const session = await request.get("auth/me");
            this.SetSession(session);
            return session;
        } catch (error) {
            this.SetSession({roles: [], isRoot: false});
            throw error;
        }
    },
    List(page,pageSize){
		return request.get(`roles?page=${page}&pageSize=${pageSize}`);
    },
    Delete(id){
        let params = {id:id};
		return request.delete(`roles/${params.id}`);
    },
    Edit(id,data){
        let ndata = {};
		ndata.roles = data.roles;
		ndata.detail = data.detail || "";
		return request.patch(`roles/${id}`,ndata);
    },
    Add(data){
        let ndata = {};
        ndata.name = data.name;
		ndata.roles = data.roles;
		return request.post("roles",ndata);
    },
    GetLang(path,objs){
        let result = _.split(path,".");
        let tag = {};

        function search(arr,obj) {
            for (const item of arr) {
                let v1 = _.find(obj,function (v) {
                    return v.mark === item;
                })
                if(v1 === undefined){
                    break;
                }
                tag = v1
                if(('children' in v1) && v1.children !== undefined){
                    search(_.tail(arr),v1.children);
                }
            }
        }
        search(result,objs);
        return tag;
    },
    GetId(path){
        return this.GetLang(path,Nav)?.id;
    },
    TileTree(tree){
        return _.flatMap(tree,(node)=>{
            let children = node.children ? roleApi.TileTree(node.children) : [];
            return [node,...children];
        });
    }
}
