#version 330 core

layout (location = 0) in vec2 a_pos;
layout (location = 1) in vec2 a_uv;

uniform mat4 u_model;

layout (std140) uniform ProjView {
    mat4 u_proj;
    mat4 u_view;
};

out vec2 v_uv;

void main() {
    v_uv = a_uv;
    gl_Position = u_proj * u_view * u_model * vec4(a_pos, 0.0, 1.0);
}
